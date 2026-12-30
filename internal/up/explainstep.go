package up

import (
	"fmt"

	"github.com/pritam-ago/unbotch/internal/checks"
	"github.com/pritam-ago/unbotch/internal/plan"
	"github.com/pritam-ago/unbotch/internal/rules"
	"github.com/pritam-ago/unbotch/internal/term"
)

// explainStep says why a test failed, from the rules a failed run gets, asked in the folder
// where the step did its work. It says whether they knew.
func explainStep(p *plan.UpPart, label, cmd, out string) bool {
	_, d := stepDiagnosis(p, cmd, out)
	if d == nil {
		return false
	}
	sayStep(p, label, cmd, d)
	for _, f := range d.Fixes {
		plan.UpSay(p, label, "  try      unbotch "+cmd+", which can do this: "+f.Desc)
	}
	return true
}

// sayStep prints what the rules found about a step, all but the fixes.
func sayStep(p *plan.UpPart, label, cmd string, d *checks.Diagnosis) {
	defer inStepFolder(p, cmd)()
	in := plan.StepFolder(p.Dir, cmd)
	p.Found = append(p.Found, d.Cause)
	plan.UpSay(p, label, term.Red("failed: ")+d.Cause)
	if rel := rules.RelSlash(p.Dir, in); rel != "." {
		plan.UpSay(p, label, term.Dim("  in "+rel))
	}
	if d.File != "" && checks.Exists(d.File) {
		plan.UpSay(p, label, term.Dim(fmt.Sprintf("  %s:%d", d.File, d.Line)))
	}
	for _, c := range d.Checks {
		plan.UpSay(p, label, term.Dim("  checked  "+c))
	}
	for _, a := range d.Advice {
		plan.UpSay(p, label, "  try      "+a)
	}
}
