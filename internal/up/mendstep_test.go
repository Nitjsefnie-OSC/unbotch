package up

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/pritam-ago/unbotch/internal/plan"
	"github.com/pritam-ago/unbotch/internal/testkit"
	"github.com/pritam-ago/unbotch/internal/testkit/upkit"
)

// fakeMvn builds only when it's told to run Lombok, as Maven does on Java 23 and newer.
const fakeMvn = `#!/bin/sh
case "$*" in *maven.compiler.proc=full*) exit 0 ;; esac
echo "[ERROR] /p/A.java:[5,9] cannot find symbol"
echo "[ERROR]   symbol:   variable log"
exit 1
`

// A build that fails for a reason unbotch can do something about is mended and run again, when
// the answer is yes.
func TestMendStep(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake mvn is a shell script")
	}
	for _, c := range []struct {
		answers, want string
		ok            bool
	}{
		{"y\n", "works now", true},
		{"n\n", "which can do this: tell the compiler to run it", false},
		{"", "so it won't run", false},
	} {
		dir := testkit.Setup(t, map[string]string{"pom.xml": "<artifactId>lombok</artifactId>"})
		bin := t.TempDir()
		os.WriteFile(filepath.Join(bin, "mvn"), []byte(fakeMvn), 0o755)
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		upkit.WithInput(t, c.answers)
		p := &plan.UpPart{Part: &plan.Part{Name: "api", Folder: ".", Build: "mvn package"}, Kind: "java", Dir: dir, Root: dir}
		ok := false
		out := testkit.CaptureStderr(t, func() { ok = preparePart(p) })
		if ok != c.ok || !strings.Contains(out, c.want) || !strings.Contains(out, "Lombok didn't run") {
			t.Errorf("answers %q: ran %v, want %v with %q in:\n%s", c.answers, ok, c.ok, c.want, out)
		}
	}
}

// An install that isn't npm's says why it failed too.
func TestInstallSaysWhy(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake pip is a shell script")
	}
	dir, bin := testkit.Setup(t, map[string]string{"requirements.txt": "pyscard\n"}), t.TempDir()
	os.WriteFile(filepath.Join(bin, "poetry"), []byte("#!/bin/sh\necho '      src/helpers.c:28:10: fatal error: winscard.h: No such file or directory'\nexit 1\n"), 0o755)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("UNBOTCH_CONFIG_DIR", t.TempDir())
	p := &plan.UpPart{Part: &plan.Part{Name: "api", Folder: ".", Install: "poetry install"}, Kind: "python", Dir: dir, Root: dir}
	out := testkit.CaptureStderr(t, func() { preparePart(p) })
	if !strings.Contains(out, "winscard.h") || !strings.Contains(out, "failed: ") {
		t.Errorf("no reason in:\n%s", out)
	}
}
