package up

import (
	"errors"
	"os"
	"strings"

	"github.com/pritam-ago/unbotch/internal/checks"
	"github.com/pritam-ago/unbotch/internal/explain"
	"github.com/pritam-ago/unbotch/internal/plan"
	"github.com/pritam-ago/unbotch/internal/rules"
	"github.com/pritam-ago/unbotch/internal/term"
)

// mendLimit is how many fixes, one after the other, a step may get.
const mendLimit = 4

// mendStep says why a part's install or build failed, offers what unbotch can do about it, and
// runs the step again after each fix that's taken. It says whether the step works now, and
// whether the reason was known.
func mendStep(p *plan.UpPart, label, cmd, out string) (works, known bool) {
	tried := map[string]bool{}
	for round := 0; round < mendLimit; round++ {
		t, d := stepDiagnosis(p, cmd, out)
		if d == nil {
			return false, known
		}
		known = true
		sayStep(p, label, cmd, d)
		var fix *checks.Fix
		for i := range d.Fixes {
			if !tried[d.Fixes[i].Desc] {
				fix = &d.Fixes[i]
				break
			}
		}
		if fix == nil {
			return false, true
		}
		q := p.Name + ": " + fix.Desc + "?"
		if fix.Does != "" {
			q += " It " + fix.Does
		}
		if term.Questions.Confirm(q) != term.Yes {
			plan.UpSay(p, label, "  try      unbotch "+cmd+", which can do this: "+fix.Desc)
			return false, true
		}
		tried[fix.Desc] = true
		next, err := applyFix(p, t, cmd, fix)
		if err != nil {
			plan.UpSay(p, label, term.Red("that fix failed: ")+err.Error())
			return false, true
		}
		cmd = next
		plan.UpSay(p, label, cmd)
		if out, err = stepOutAs(p, label, cmd); err == nil {
			return true, true
		}
	}
	return false, known
}

// withOtherNode offers the Node a failed step asks for, and runs the step again with it. It says
// whether it works now, and what it said instead: "" when no other Node was tried.
func withOtherNode(p *plan.UpPart, label, cmd, out string) (works bool, next string) {
	t := &rules.Target{Cmd: strings.Fields(cmd), Env: p.Env}
	back := inStepFolder(p, cmd)
	fix := rules.OtherNode(t, out)
	back()
	if fix == nil || checks.Contains(p.Declined, fix.Desc) {
		return false, ""
	}
	p.Declined = append(p.Declined, fix.Desc) // once is enough, whatever comes of it
	if term.Questions.Confirm(p.Name+": "+fix.Desc+"? It "+fix.Does) != term.Yes {
		return false, ""
	}
	if err := fix.Apply(); err != nil {
		plan.UpSay(p, label, term.Red("that fix failed: ")+err.Error())
		return false, ""
	}
	p.Env = t.Env
	plan.UpSay(p, label, cmd)
	out, err := stepOutAs(p, label, cmd)
	if err == nil {
		return true, ""
	}
	return false, out
}

// stepDiagnosis asks the rules about a failed step, in the folder where it did its work.
func stepDiagnosis(p *plan.UpPart, cmd, out string) (*rules.Target, *checks.Diagnosis) {
	defer inStepFolder(p, cmd)()
	t := &rules.Target{Cmd: strings.Fields(cmd)}
	if plain(cmd) {
		t.Lang = checks.LangOfCmd(t.Cmd)
	}
	if d := explain.Ask(t, out); d != nil {
		return t, d
	}
	return t, explain.Explain(out).Diagnosis
}

// applyFix does what the fix does, and gives the step's command after it: a fix may change it.
func applyFix(p *plan.UpPart, t *rules.Target, cmd string, fix *checks.Fix) (string, error) {
	defer inStepFolder(p, cmd)()
	before := strings.Join(t.Cmd, " ")
	if err := fix.Apply(); err != nil {
		return cmd, err
	}
	p.Env = append(p.Env, t.Env...)
	after := strings.Join(t.Cmd, " ")
	if after == before {
		return cmd, nil
	}
	if !plain(cmd) || plan.StepFolder(p.Dir, cmd) != p.Dir {
		return cmd, errors.New("it changes the command, and this one is made of several. Do it by hand: " + after)
	}
	return after, nil
}

// plain says whether cmd is one program and its words, with nothing for a shell to do.
func plain(cmd string) bool { return !strings.ContainsAny(cmd, "&|;<>()$`\"'*") }

// inStepFolder goes to the folder where cmd does its work, with the part's own settings and
// PATH. What it gives puts both back. Nothing else runs while a part is prepared.
func inStepFolder(p *plan.UpPart, cmd string) func() {
	wd, err := os.Getwd()
	if err != nil || os.Chdir(plan.StepFolder(p.Dir, cmd)) != nil {
		return func() {}
	}
	type old struct {
		name, value string
		set         bool
	}
	var was []old
	for _, e := range p.Env {
		name, value, _ := strings.Cut(e, "=")
		v, set := os.LookupEnv(name)
		was = append(was, old{name, v, set})
		os.Setenv(name, value)
	}
	return func() {
		for i := len(was) - 1; i >= 0; i-- {
			if was[i].set {
				os.Setenv(was[i].name, was[i].value)
			} else {
				os.Unsetenv(was[i].name)
			}
		}
		os.Chdir(wd)
	}
}
