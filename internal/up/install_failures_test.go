package up

import (
	"strings"
	"testing"

	"github.com/pritam-ago/unbotch/internal/checks"
	"github.com/pritam-ago/unbotch/internal/plan"
	"github.com/pritam-ago/unbotch/internal/testkit"
	"github.com/pritam-ago/unbotch/internal/testkit/upkit"
)

// unbotch up: npm refuses a pinned Node, it's explained. That Node is offered, then npm's own way out, with
// what it risks. Yes installs and the part runs; no stops it, with the reason said.
func TestUpInstallWayOut(t *testing.T) {
	if !checks.Has("npm") {
		t.Skip("npm not installed")
	}
	for _, c := range []struct {
		answer string
		runs   bool
	}{{"n\ny\n", true}, {"n\nn\n", false}} {
		t.Run(strings.ReplaceAll(strings.TrimSpace(c.answer), "\n", ""), func(t *testing.T) {
			t.Setenv("UNBOTCH_CONFIG_DIR", t.TempDir())
			dir := testkit.Setup(t, map[string]string{"package.json": `{"name":"x","version":"1.0.0","engines":{"node":"13.12.0"}}`, ".npmrc": "engine-strict=true\n"})
			p := &plan.UpPart{Part: &plan.Part{Name: "app", Folder: ".", Install: "npm install --offline", Run: "node a.js"}, Kind: "node", Dir: dir}
			q := upkit.WithInput(t, c.answer)
			var ok bool
			out := testkit.CaptureStderr(t, func() { ok = preparePart(p) })
			if len(q.Asked) != 2 || !strings.Contains(q.Asked[0], "use Node 13 for this") || !strings.Contains(q.Asked[1], "npm install --offline --engine-strict=false") || !strings.Contains(q.Asked[1], "risk") {
				t.Errorf("asked %q:\n%s", q.Asked, out)
			}
			if ok != c.runs || !strings.Contains(out, "wants Node 13.12.0") {
				t.Errorf("runs %v, want %v:\n%s", ok, c.runs, out)
			}
		})
	}
}
