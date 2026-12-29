package rules

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/pritam-ago/unbotch/internal/testkit"
)

// A .gitignore made for Python has lib/, which keeps a web app's lib folder out of git too: the
// file exists only where it was written.
func TestAliasFileGitIgnores(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := testkit.Setup(t, map[string]string{".gitignore": "node_modules\nlib/\n", "client/tsconfig.json": `{"compilerOptions":{"paths":{"@/*":["./*"]}}}`})
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("%s", out)
	}
	wd, _ := os.Getwd()
	defer os.Chdir(wd)
	os.Chdir(dir + "/client")
	out := "./app/login/page.tsx\nModule not found: Can't resolve '@/lib/api'\n"
	d := aliasNotSetUp(&Target{Lang: "node"}, &Result{Exit: 1, Out: out})
	all := d.Cause + "\n" + strings.Join(append(d.Checks, d.Advice...), "\n")
	for _, want := range []string{"lib/api, which doesn't exist", ".gitignore:2 (lib/)", "git add -f lib"} {
		if !strings.Contains(all, want) {
			t.Errorf("want %q in:\n%s", want, all)
		}
	}
	if strings.Contains(all, "shadcn") {
		t.Errorf("lib/api isn't what shadcn makes:\n%s", all)
	}
}

// A root script starts the web app in its own folder: the alias is set up there, not here.
func TestAliasInPartFolder(t *testing.T) {
	dir := testkit.Setup(t, map[string]string{"package.json": "{}", "client/package.json": "{}", "client/app/login/page.tsx": "x",
		"client/tsconfig.json": `{"compilerOptions":{"paths":{"@/*":["./*"]}}}`})
	wd, _ := os.Getwd()
	defer os.Chdir(wd)
	os.Chdir(dir)
	for _, out := range []string{
		"[1]  \u2a2f ./app/login/page.tsx:1:1\n[1] Module not found: Can't resolve '@/lib/api'\n",
		"./app/login/page.tsx\r\nModule not found: Can't resolve '@/lib/api'\r\n",
	} {
		d := aliasNotSetUp(&Target{Lang: "node"}, &Result{Exit: 1, Out: out})
		if !strings.Contains(d.Cause, "points at client/lib/api, which doesn't exist") || !strings.Contains(strings.Join(d.Checks, " "), "client/tsconfig.json maps") {
			t.Errorf("%s\n%q", d.Cause, d.Checks)
		}
	}
}
