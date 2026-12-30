package up

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/pritam-ago/unbotch/internal/plan"
	"github.com/pritam-ago/unbotch/internal/testkit"
	"github.com/pritam-ago/unbotch/internal/testkit/upkit"
)

// Two parts that want one port both run: the second is offered another.
func TestMoveSecondPart(t *testing.T) {
	port := testkit.FreePort(t)
	for _, c := range []struct{ script, run, want, env string }{
		{"vite", "npm run dev", "npm run dev -- --port N", ""},
		{"vite --host", "pnpm run dev", "pnpm run dev --port N", ""},
		{"next dev", "npm run dev", "npm run dev", "PORT=N"},
		{"cross-env BROWSER=none react-scripts start", "yarn dev", "yarn dev", "PORT=N"},
		{"vite --port 3000", "npm run dev", "", ""},
		{"vite build && vite preview", "npm run dev", "", ""},
	} {
		dir := testkit.Setup(t, map[string]string{"web/package.json": `{"scripts": {"dev": "` + c.script + `"}}`})
		p := &plan.UpPart{Part: &plan.Part{Name: "web", Folder: "web", Run: c.run, Port: port}, Kind: "none", Dir: filepath.Join(dir, "web")}
		q := upkit.WithInput(t, "y\n")
		why := checkPart(p, []*plan.UpPart{p}, map[int]string{port: "admin"})
		if c.want == "" {
			if !strings.Contains(why, "admin wants port") || len(q.Asked) > 0 {
				t.Errorf("%s: can't move, but %q", c.script, why)
			}
			continue
		}
		n := strconv.Itoa(p.Port)
		if why != "" || p.Port == port || p.Run != strings.ReplaceAll(c.want, "N", n) || strings.Join(p.Env, " ") != strings.ReplaceAll(c.env, "N", n) {
			t.Errorf("%s: %q, port %d, run %q, env %v", c.script, why, p.Port, p.Run, p.Env)
		}
	}
}

// A test tool that isn't there skips the tests. The app still starts.
func TestMissingTestTool(t *testing.T) {
	dir := testkit.Setup(t, map[string]string{"api/x": ""})
	upkit.WithInput(t, "")
	p := &plan.UpPart{Part: &plan.Part{Name: "api", Folder: "api", Test: "nosuchpytest -x", Run: "go run ."}, Kind: "go", Dir: filepath.Join(dir, "api")}
	if why := checkPart(p, nil, map[int]string{}); why != "" || p.Test != "" || p.Warnings != 1 {
		t.Errorf("%q, test %q, %d warnings", why, p.Test, p.Warnings)
	}
}
