package up

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"github.com/pritam-ago/unbotch/internal/checks"
	"github.com/pritam-ago/unbotch/internal/plan"
	"github.com/pritam-ago/unbotch/internal/rules"
	"github.com/pritam-ago/unbotch/internal/services"
	"github.com/pritam-ago/unbotch/internal/term"
)

// checkSummary is the check line after the checks: ok, or how many warnings.
func checkSummary(warnings int) string {
	switch warnings {
	case 0:
		return "ok"
	case 1:
		return term.Yellow("1 warning")
	}
	return term.Yellow(fmt.Sprintf("%d warnings", warnings))
}

// getManager offers to install the package manager tool, which isn't here. It returns why the
// part can't start without it, or "" once it's installed.
func getManager(p *plan.UpPart, all []*plan.UpPart, tool string) string {
	want := ""
	if name, v := checks.ProjectManager(p.Dir); name == tool {
		want = v
	}
	node := nodeVersionNow()
	get := rules.ManagerInstall(tool, node, want)
	missing := tool + " isn't installed, or isn't on your PATH"
	if len(get.Steps) == 0 {
		return missing + ". " + get.Note
	}
	how := missing + ". To install it: " + get.String()
	if node != "" {
		how += ", for Node " + node
	}
	if !get.Ready() || !askGet(p, all, tool, fmt.Sprintf("%s isn't installed. Install it with %s?", tool, get)) {
		return how
	}
	if err := get.Run(tool); err != nil {
		return "couldn't install " + tool + ": " + err.Error()
	}
	plan.UpSay(p, "check", "installed "+tool)
	return ""
}

// oldYarn offers corepack's yarn when the project asks for yarn 2 or newer and the yarn here is
// yarn 1, which refuses to run in it.
func oldYarn(p *plan.UpPart, all []*plan.UpPart) string {
	tool, want := checks.ProjectManager(p.Dir)
	if tool != "yarn" || want == "" || strings.HasPrefix(want, "1.") || !strings.HasPrefix(p.Install+p.Run, "yarn") {
		return ""
	}
	c := exec.Command("yarn", "--version") // in the part: corepack's yarn picks the version there
	c.Dir, c.Env = p.Dir, append(os.Environ(), "COREPACK_ENABLE_DOWNLOAD_PROMPT=0")
	out, _ := c.CombinedOutput()
	if v := strings.TrimSpace(string(out)); !strings.HasPrefix(v, "1.") && !strings.Contains(v, "global version of Yarn is 1.") {
		return ""
	}
	get := rules.ManagerInstall("yarn", nodeVersionNow(), want)
	why := "the project wants yarn " + want + ", and the yarn here is yarn 1. To get it: " + get.String()
	if !get.Ready() || !askGet(p, all, "yarn "+want, fmt.Sprintf("the project wants yarn %s, and the yarn here is yarn 1. Run %s?", want, get)) {
		return why
	}
	if err := get.Run("yarn"); err != nil {
		return "couldn't get yarn " + want + ": " + err.Error()
	}
	return ""
}

// askGet asks once whether to install tool: a no for one part is a no for the rest.
func askGet(p *plan.UpPart, all []*plan.UpPart, tool, q string) bool {
	for _, o := range all {
		if checks.Contains(o.Declined, tool) {
			return false
		}
	}
	if term.Questions.Confirm(p.Name+": "+q) == term.Yes {
		return true
	}
	p.Declined = append(p.Declined, tool)
	return false
}

// checkPart checks what a part needs before it starts. It returns why the part can't start,
// or "", and prints warnings for the rest. taken holds the ports earlier parts claimed.
func checkPart(p *plan.UpPart, all []*plan.UpPart, taken map[int]string) string {
	// Tools: the first word of each command.
	seen := map[string]bool{}
	needed := append([]string{p.Install, p.Build, p.Run}, p.Setup...)
	if why := noTestTool(p, needed); why != "" { // the app can still start
		p.Warn(term.Yellow(why) + ", so its tests are skipped: " + p.Test)
		p.Test = ""
	}
	for _, cmd := range append(needed, p.Test) {
		f := strings.Fields(cmd)
		if len(f) == 0 || seen[f[0]] || strings.ContainsAny(f[0], `/\`) {
			continue
		}
		seen[f[0]] = true
		if p.Kind == "python" && fromPackages[f[0]] {
			if p.Venv == "" || checks.Has("python") || checks.Has("python3") || checks.Has("py") {
				if p.Venv != "" || checks.Has(f[0]) {
					continue // the virtual environment has it
				}
			} else {
				return "Python isn't installed, or isn't on your PATH"
			}
		}
		if !checks.Has(f[0]) {
			if f[0] == "pnpm" || f[0] == "yarn" || f[0] == "bun" {
				if why := getManager(p, all, f[0]); why != "" {
					return why
				}
				continue
			}
			if get := rules.PyManagerInstall(f[0]); get.Ready() && askGet(p, all, f[0], fmt.Sprintf("%s isn't installed. Install it with %s?", f[0], get)) {
				if err := get.Run(f[0]); err != nil {
					return "couldn't install " + f[0] + ": " + err.Error()
				}
				plan.UpSay(p, "check", "installed "+f[0])
				continue
			}
			if how := rules.ToolInstall(f[0], runtime.GOOS); how != "" {
				return f[0] + " isn't installed, or isn't on your PATH. To install it: " + how
			}
			return f[0] + " isn't installed, or isn't on your PATH"
		}
	}
	if why := oldYarn(p, all); why != "" {
		return why
	}
	if p.Kind == "node" && !checks.Has("node") {
		return "node isn't installed, or isn't on your PATH"
	}
	if plan.RunsTauri(p.Dir, p.Run) && !checks.Has("cargo") {
		return "Rust isn't installed, or isn't on your PATH, and Tauri needs it. To install it: " + rules.ToolInstall("cargo", runtime.GOOS)
	}

	// Ports: free, and not wanted by another part. A busy one gets the fixes plain unbotch offers.
	for i, port := range append([]int{p.Port}, p.MorePorts...) {
		if port == 0 {
			continue
		}
		if other := taken[port]; other != "" {
			why := fmt.Sprintf("%s wants port %d too. Give one of them another port in RUN.md", other, port)
			move, ok := moveOffer(p, all, port, taken)
			if i > 0 || !ok {
				return why
			}
			plan.UpSay(p, "check", term.Yellow(fmt.Sprintf("%s wants port %d too", other, port)))
			if !askOffers(p, []portOffer{move}) {
				return why
			}
			port = p.Port
		}
		if checks.BindErr(port) != nil {
			d := checks.ExplainPort(port, nil)
			why := fmt.Sprintf("port %d is busy: %s", port, strings.Join(append([]string{d.Cause}, d.Checks...), "; "))
			plan.UpSay(p, "check", term.Yellow(why))
			if !fixBusyPort(p, all, port, i == 0, d, taken) {
				busyAdvice(p, all, port, i == 0, d)
				return fmt.Sprintf("port %d is busy, and nothing was changed", port)
			}
			if i == 0 {
				port = p.Port // it may have moved
			}
		}
		taken[port] = p.Name
	}

	// .env: offered from a sample beside it (.env.example, .env.sample, ...), in the part's
	// folder or a folder it runs, never overwritten.
	for _, s := range rules.EnvSamplesNear(p.Dir) {
		env, example := s.Target, s.Sample
		if envAsked(all, env) {
			continue // another part in this folder reads the same file
		}
		p.EnvAsked = append(p.EnvAsked, env)
		tgt, smp := rules.RelSlash(p.Dir, env), rules.RelSlash(p.Dir, example)
		if !checks.Exists(env) {
			if term.Questions.Confirm(fmt.Sprintf("%s: there's no %s, only %s. Create %s from it?", p.Name, tgt, smp, tgt)) == term.Yes {
				if err := rules.CopyNew(example, env); err != nil {
					p.Warn(term.Yellow("couldn't create "+tgt+": ") + err.Error())
				} else {
					plan.UpSay(p, "check", "created "+tgt+" from "+smp+". Fill in its values if they're placeholders")
				}
			} else {
				p.Warn(term.Yellow("no "+tgt+": ") + "the app may miss its settings")
			}
		}
		fillAddresses(p, env, tgt)
		makeSecrets(p, env, tgt, leftEmpty(all, env, example))
		if names := leftEmpty(all, env, example); len(names) > 0 {
			list := strings.Join(names, ", ")
			if term.Questions.Wait(p.Name + ": fill in " + list + " in " + tgt + ", then press Enter") {
				if names = leftEmpty(all, env, example); len(names) > 0 {
					p.Warn(term.Yellow("still empty in " + tgt + ": " + strings.Join(names, ", ")))
				}
			} else {
				p.Warn(term.Yellow("empty in "+tgt+": "+list) + ". Fill them in if the app needs them")
			}
		}
	}

	giveSettings(p)
	if !sharesFolder(p, all) {
		offerConfigs(p)
	}

	// Services: what it needs, where the app and compose disagree, and what isn't answering.
	ns := plan.NeedsOf(p, all)
	var list []string
	for _, n := range ns {
		list = append(list, n.String())
	}
	if len(list) > 0 {
		plan.UpSay(p, "needs", strings.Join(list, ", "))
	}
	if len(p.Optional) > 0 {
		plan.UpSay(p, "needs", term.Dim("not started, because it runs without them: "+strings.Join(p.Optional, ", ")))
	}
	root := p.Root
	if root == "" {
		root = filepath.Dir(p.Dir)
	}
	services.CheckRemote(p, ns)
	for _, m := range services.PortMismatches(root, p.Folder, ns) {
		p.Warn(term.Yellow("ports differ: ") + m)
	}
	for _, n := range ns {
		port := strconv.Itoa(n.Port)
		if !n.Remote {
			if msg := checks.DoubleHeld(n.Port); msg != "" {
				p.Warn(term.Yellow(plan.ServiceLabel(n.Service)+": ") + msg)
			}
		}
		if n.Remote || checks.Listening("127.0.0.1:"+port) || checks.Listening("[::1]:"+port) {
			continue
		}
		p.Warn(term.Yellow(notAnswering(n)+". ") + services.HowToStart(p.Dir, n))
	}
	return ""
}

// noTestTool says which program only the part's tests need, and that it isn't there, or "".
func noTestTool(p *plan.UpPart, others []string) string {
	tool, _, _ := strings.Cut(p.Test, " ")
	if tool == "" || strings.ContainsAny(tool, `/\\`) || checks.Has(tool) || p.Kind == "python" && p.Venv != "" && fromPackages[tool] {
		return ""
	}
	for _, c := range others {
		if first, _, _ := strings.Cut(c, " "); first == tool {
			return ""
		}
	}
	return tool + " isn't installed"
}

// sharesFolder: a part before p in the list has the same folder, so its files were asked about.
func sharesFolder(p *plan.UpPart, all []*plan.UpPart) bool {
	for _, q := range all {
		if q == p {
			return false
		}
		if filepath.Clean(q.Dir) == filepath.Clean(p.Dir) {
			return true
		}
	}
	return false
}

func envAsked(all []*plan.UpPart, env string) bool {
	for _, q := range all {
		if checks.Contains(q.EnvAsked, env) {
			return true
		}
	}
	return false
}

// emptyInBoth lists the names .env leaves empty that .env.example leaves empty too: values
// the user is meant to fill in. Only names: values are never shown.
func emptyInBoth(env, example string) []string {
	if !checks.Exists(env) || !checks.Exists(example) {
		return nil
	}
	have, want := checks.ParseEnvFile(env), checks.ParseEnvFile(example)
	var names []string
	for k, v := range have {
		if w, ok := want[k]; ok && v == "" && w == "" {
			names = append(names, k)
		}
	}
	sort.Strings(names)
	return names
}

// fixBusyPort offers what plain unbotch offers for a busy port: another port, if it's the
// part's main port and its code reads PORT, and stopping the owner, with all of stopOwner's
// checks. Another port comes first, unless another part points at the busy one: then stopping
// the owner comes first, and the move is asked second, with that warning. It always asks, even
// with -y. It returns true once the part can start.
func fixBusyPort(p *plan.UpPart, all []*plan.UpPart, port int, main bool, d *checks.Diagnosis, taken map[int]string) bool {
	var offers []portOffer
	for _, f := range d.Fixes {
		offers = append(offers, portOffer{Fix: f})
	}
	if main {
		if move, ok := moveOffer(p, all, port, taken); ok && len(move.warnings) == 0 {
			offers = append([]portOffer{move}, offers...)
		} else if ok {
			offers = append(offers, move)
		}
	}
	return askOffers(p, offers)
}

// portOffer is one way out of a port that's taken.
type portOffer struct {
	checks.Fix
	warnings []string // shown just before it's asked
}

// moveOffer is running p on another port than port: its code reads PORT, or its framework takes
// one. ok is false when it can't be moved from here.
func moveOffer(p *plan.UpPart, all []*plan.UpPart, port int, taken map[int]string) (o portOffer, ok bool) {
	free := freeFor(port, all, taken)
	if free == 0 {
		return o, false
	}
	how, apply := "", func() {}
	if f, n := rules.PortFromEnv(p.Dir); f != "" && !strings.Contains(p.Run, "PORT=") {
		how = fmt.Sprintf(" (your code reads PORT: %s:%d)", f, n)
		apply = func() { p.Env = setVar(p.Env, "PORT", strconv.Itoa(free)) }
	} else if h, a := movePort(p, free); h != "" {
		how, apply = ", "+h, a
	} else {
		return o, false
	}
	for _, m := range pointsAt(p, all, port) {
		o.warnings = append(o.warnings, fmt.Sprintf("%s points at port %d: it would still use the old port", m, port))
	}
	o.Fix = checks.Fix{Desc: fmt.Sprintf("run on port %d instead%s", free, how), Apply: func() error {
		apply()
		p.Port = free
		p.Warnings += len(o.warnings) // they still point at the old port
		return nil
	}}
	return o, true
}

// askOffers asks about each in turn, until one is taken. It returns true once the part can start.
func askOffers(p *plan.UpPart, offers []portOffer) bool {
	for _, o := range offers {
		for _, w := range o.warnings {
			plan.UpSay(p, "check", term.Yellow(w))
		}
		switch term.Questions.Confirm(p.Name + ": " + o.Desc + "?") {
		case term.Yes:
			if err := o.Apply(); err != nil {
				plan.UpSay(p, "check", term.Red("that didn't work: ")+err.Error())
				return false
			}
			plan.UpSay(p, "check", term.Green("done: ")+o.Desc)
			return true
		case term.NoOne:
			plan.UpSay(p, "check", term.Dim("no fix applied: run unbotch up in a terminal to answer"))
			return false
		}
	}
	return false
}

// freeFor finds a free port after port that no part has claimed or plans to use.
func freeFor(port int, all []*plan.UpPart, taken map[int]string) int {
	used := func(n int) bool {
		if taken[n] != "" {
			return true
		}
		for _, q := range all {
			if q.Port == n || checks.ContainsInt(q.MorePorts, n) {
				return true
			}
		}
		return false
	}
	for f := checks.FreePort(port); f > 0; f = checks.FreePort(f) {
		if !used(f) {
			return f
		}
	}
	return 0
}

// pointsAt lists where the other parts point at port: their config files and their env lines.
func pointsAt(p *plan.UpPart, all []*plan.UpPart, port int) []string {
	var found []string
	inside := func(path, dir string) bool {
		rel, err := filepath.Rel(dir, path)
		return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
	}
	for _, q := range all {
		if q == p || filepath.Clean(q.Dir) == filepath.Clean(p.Dir) {
			continue
		}
		for _, f := range checks.PortMentionsIn(q.Dir, port, func(f string) bool { return inside(f, p.Dir) }) {
			rel, _ := filepath.Rel(q.Dir, f)
			found = append(found, fmt.Sprintf("%s (%s)", q.Name, filepath.ToSlash(filepath.Join(q.Folder, rel))))
		}
		for _, e := range q.Env {
			if checks.PointsAtPort(port).MatchString(e) {
				k, _, _ := strings.Cut(e, "=")
				found = append(found, fmt.Sprintf("%s (its env %s)", q.Name, k))
			}
		}
	}
	return found
}

// setVar sets k=v in env, replacing an earlier k.
func setVar(env []string, k, v string) []string {
	for i, e := range env {
		if strings.HasPrefix(e, k+"=") {
			env[i] = k + "=" + v
			return env
		}
	}
	return append(env, k+"="+v)
}

// notAnswering says a local service isn't answering on its port, and how that port is known.
func notAnswering(n plan.Need) string {
	switch {
	case n.Usual:
		return fmt.Sprintf("%s isn't answering on its usual port, %d (nothing in its settings names a port)", plan.ServiceLabel(n.Service), n.Port)
	case n.From != "package" && n.From != "":
		return fmt.Sprintf("%s isn't answering on port %d (%s)", plan.ServiceLabel(n.Service), n.Port, n.From)
	}
	return fmt.Sprintf("%s isn't answering on port %d", plan.ServiceLabel(n.Service), n.Port)
}
