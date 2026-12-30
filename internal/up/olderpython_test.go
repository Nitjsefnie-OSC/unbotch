package up

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/pritam-ago/unbotch/internal/plan"
	"github.com/pritam-ago/unbotch/internal/testkit"
	"github.com/pritam-ago/unbotch/internal/testkit/upkit"
)

func TestBlockedPackages(t *testing.T) {
	for out, want := range map[string]string{
		"ERROR: Could not find a version that satisfies the requirement uagents==0.19.0 (from versions: 0.1.0)\nERROR: No matching distribution found for uagents==0.19.0\n":                                                                                                                            "uagents==0.19.0",
		"Collecting pyscard==2.3.2 (from -r requirements.txt (line 9))\n  Downloading pyscard-2.3.2.tar.gz (155 kB)\nCollecting six\n  ERROR: Failed building wheel for pyscard\nFailed to build pyscard\nERROR: Failed to build installable wheels for some pyproject.toml based projects (pyscard)\n": "pyscard==2.3.2",
		"Collecting Flask\nCollecting Pillow==9.5.0 (from -r r.txt)\n  Getting requirements to build wheel: finished with status 'error'\n  error: subprocess-exited-with-error\n":                                                                                                                      "pillow==9.5.0",
		"  × Failed to build `jiter==0.9.0`\n  ├─▶ The build backend returned an error\n":                                                                                                                                                                                                               "jiter==0.9.0",
		"Collecting numpy<2,>=1.21 (from x)\n  Downloading numpy-1.21.6.zip\nCollecting my_lib==1.0\nFailed to build numpy my-lib\n":                                                                                                                                                                    "my-lib==1.0 numpy<2,>=1.21",
		"  Downloading old_thing-1.2.3.tar.gz\nFailed to build old-thing\n":                                                                                                                                                                                                                             "old-thing==1.2.3",
		"ERROR: Could not install packages due to an OSError: No space left on device\n":                                                                                                                                                                                                                "",
		"Collecting flask\nERROR: Cannot install a==1 and b==2 because these package versions have conflicting dependencies.\n":                                                                                                                                                                         "",
	} {
		if got := strings.Join(blocked(out), " "); got != want {
			t.Errorf("got %q, want %q from:\n%s", got, want, out)
		}
	}
}

// A package with no file for this Python: the environment is made again with one it has a file
// for, when the answer is yes, and the install runs again.
func TestOlderPython(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake Pythons are shell scripts")
	}
	bin := t.TempDir()
	script := func(name, text string) string {
		f := filepath.Join(bin, name)
		os.WriteFile(f, []byte("#!/bin/sh\n"+text), 0o755)
		return f
	}
	// A Python that makes an environment whose own python says the same version
	py := func(name, minor string) string {
		return script(name, `[ "$1" = --version ] && { echo Python 3.`+minor+`.1; exit; }
for d; do :; done
mkdir -p "$d/bin"; echo "3.`+minor+`" > "$d/pyvenv.cfg"; cp "$0" "$d/bin/python"
`)
	}
	now, old := py("python3", "14"), py("old", "11")
	script("pip", `if grep -q 3.11 "$VIRTUAL_ENV/pyvenv.cfg"; then exit 0; fi
echo "Collecting Pillow==9.5.0"; echo "Failed to build Pillow"; exit 1
`)
	defer func(a func() map[int][]string, b func([]string, []string, int) bool) { pythonsHere, readyMade = a, b }(pythonsHere, readyMade)
	pythonsHere = func() map[int][]string { return map[int][]string{14: {now}, 13: {"no"}, 11: {old}} }
	asked := ""
	readyMade = func(pip, specs []string, minor int) bool {
		asked += fmt.Sprint(specs, minor, " ")
		return minor <= 12
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	for answer, ok := range map[string]bool{"y\n": true, "n\n": false} {
		t.Setenv("UNBOTCH_CONFIG_DIR", t.TempDir())
		dir := testkit.Setup(t, map[string]string{"requirements.txt": "Pillow==9.5.0\n"})
		upkit.WithInput(t, answer)
		p := &plan.UpPart{Part: &plan.Part{Name: "api", Folder: ".", Install: "pip install -r requirements.txt"}, Kind: "python", Dir: dir, Root: dir}
		p.Venv = filepath.Join(dir, ".venv")
		p.Env = []string{"VIRTUAL_ENV=" + p.Venv}
		got := false
		out := testkit.CaptureStderr(t, func() { got = preparePart(p) })
		if got != ok || !strings.Contains(out, "pillow==9.5.0 has a ready-made file for Python 3.11, and none for the 3.14 in use") {
			t.Errorf("answer %q: ran %v, want %v:\n%s\n%s", answer, got, ok, out, asked)
		}
	}
}
