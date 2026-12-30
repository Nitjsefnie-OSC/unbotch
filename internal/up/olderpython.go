package up

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/pritam-ago/unbotch/internal/checks"
	"github.com/pritam-ago/unbotch/internal/plan"
	"github.com/pritam-ago/unbotch/internal/term"
)

// A project's pinned packages are often older than the newest Python: they have no ready-made file
// for it, and their source doesn't build with it. The way out is a Python of the project's time.
// Which one that is, pip can say without installing anything.

// oldestPython is the oldest 3.x worth trying.
const oldestPython = 8

var (
	notBuiltList = regexp.MustCompile(`(?m)Failed to build ([A-Za-z0-9][\w.-]*(?: [A-Za-z0-9][\w.-]*)*)\s*$`)
	notBuiltOne  = regexp.MustCompile("(?:Failed building wheel for |Failed to build ['`‘]|one of the following issues with |╰─> )([A-Za-z0-9][\\w.-]*)(?:==([\\w.]+)| \\(v?([\\d][\\w.]*)\\))?")
	buildingFor  = regexp.MustCompile(`(?m)^\s*Collecting ([A-Za-z0-9][\w.-]*)(?:\[[^\]]*\])?([=~<>!][^\s]*)?`)
	askedFor     = regexp.MustCompile(`Could not find a version that satisfies the requirement ([A-Za-z0-9][\w.-]*)(?:\[[^\]]*\])?([=~<>!][^\s]*)?`)
	buildBroke   = regexp.MustCompile(`metadata-generation-failed|subprocess-exited-with-error|BackendUnavailable|Failed building wheel|Failed to build|Cannot import 'setuptools`)
	notAName     = map[string]bool{"installable": true, "See": true, "wheel": true, "a": true, "one": true}
)

// blocked lists the packages an install couldn't get for this Python, as pip's name and version.
func blocked(out string) []string {
	if m := askedFor.FindStringSubmatch(out); m != nil {
		return []string{m[1] + m[2]}
	}
	if !buildBroke.MatchString(out) {
		return nil
	}
	norm := func(n string) string { return strings.ToLower(strings.NewReplacer("_", "-", ".", "-").Replace(n)) }
	collected := buildingFor.FindAllStringSubmatch(out, -1)
	version := map[string]string{}
	add := func(name, v string) {
		if name == "" || notAName[name] {
			return
		}
		if version[norm(name)] == "" {
			version[norm(name)] = v
		}
	}
	for _, m := range notBuiltList.FindAllStringSubmatch(out, -1) {
		for _, n := range strings.Fields(m[1]) {
			add(n, "")
		}
	}
	for _, m := range notBuiltOne.FindAllStringSubmatch(out, -1) {
		if v := m[2] + m[3]; v != "" {
			add(m[1], "=="+v)
		} else if !notAName[m[1]] {
			add(m[1], "")
		}
	}
	if len(version) == 0 && len(collected) > 0 { // it stopped while it looked at the last one
		last := collected[len(collected)-1]
		add(last[1], last[2])
	}
	var specs []string
	for name, v := range version {
		if v == "" {
			for _, m := range collected {
				if norm(m[1]) == name {
					v = m[2]
				}
			}
		}
		if v == "" {
			if m := regexp.MustCompile(`(?i)\b` + strings.ReplaceAll(regexp.QuoteMeta(name), `-`, `[-_.]`) + `-(\d[\w.]*?)\.(?:tar\.gz|zip)`).FindStringSubmatch(out); m != nil {
				v = "==" + m[1]
			}
		}
		specs = append(specs, name+strings.TrimSuffix(v, ";"))
	}
	sort.Strings(specs)
	return specs
}

// readyMade asks pip, or uv, whether each package has a ready-made file for Python 3.minor. It
// installs nothing. Tests replace it.
var readyMade = func(pip []string, specs []string, minor int) bool {
	tmp, err := os.MkdirTemp("", "unbotch-py")
	if err != nil {
		return false
	}
	defer os.RemoveAll(tmp)
	v := "3." + strconv.Itoa(minor)
	args := append(append([]string{}, pip[1:]...), "install", "-q", "--dry-run", "--no-deps", "--only-binary=:all:", "--python-version", v, "--target", tmp)
	_, err = checks.Quiet(30*time.Second, nil, pip[0], append(args, specs...)...)
	return err == nil
}

// aPython is a Python that can make a virtual environment: a program here, or one uv downloads.
type aPython struct {
	minor int
	cmd   []string // nil: uv has to download it
}

// pythonsHere finds the Pythons on this computer, by their 3.x number. Tests replace it.
var pythonsHere = func() map[int][]string {
	found := map[int][]string{}
	for n := oldestPython; n < 30; n++ {
		if name := fmt.Sprintf("python3.%d", n); checks.Has(name) {
			found[n] = []string{name}
		}
	}
	if home, err := os.UserHomeDir(); err == nil { // pyenv's and uv's own, which aren't on PATH
		for _, glob := range []string{".pyenv/versions/3.*/bin/python", ".pyenv/pyenv-win/versions/3.*/python.exe", ".local/share/uv/python/cpython-3.*/bin/python3", "AppData/Roaming/uv/python/cpython-3.*/python.exe"} {
			fs, _ := filepath.Glob(filepath.Join(home, filepath.FromSlash(glob)))
			for _, f := range fs {
				if m := checks.Find(`(?:versions[/\\]|cpython-)3\.(\d+)`, f); m != nil && found[checks.Atoi(m[1])] == nil {
					found[checks.Atoi(m[1])] = []string{f}
				}
			}
		}
	}
	if runtime.GOOS == "windows" && checks.Has("py") {
		out, _ := checks.Quiet(10*time.Second, nil, "py", "-0")
		for _, m := range regexp.MustCompile(`3\.(\d+)`).FindAllStringSubmatch(out, -1) {
			if n := checks.Atoi(m[1]); found[n] == nil {
				found[n] = []string{"py", "-3." + m[1]}
			}
		}
	}
	return found
}

// minorOf is the x of "Python 3.x.y".
func minorOf(version string) int {
	if m := checks.Find(`\b3\.(\d+)`, version); m != nil {
		return checks.Atoi(m[1])
	}
	return 0
}

// envPython is the program and the 3.x number of the Python the part installs with.
func envPython(p *plan.UpPart) (string, int) {
	defer inStepFolder(p, p.Install)()
	py := checks.Python()
	if p.Venv != "" {
		for _, n := range []string{"python", "python.exe", "python3"} {
			if f := filepath.Join(venvBin(p.Venv), n); checks.Exists(f) {
				py = f
				break
			}
		}
	}
	out, err := checks.Quiet(10*time.Second, nil, py, "--version")
	if err != nil {
		return py, 0
	}
	return py, minorOf(out)
}

// olderPython is asked when a Python part's install failed: when a package it couldn't get has a
// ready-made file for an older Python, it offers to make the environment with that one, and
// installs again. It says whether the install works now.
func olderPython(p *plan.UpPart, out string) bool {
	uvProject := strings.HasPrefix(p.Install, "uv sync")
	if p.Kind != "python" || p.Venv == "" && !uvProject || strings.Contains(p.Install, "&&") {
		return false
	}
	py, now := envPython(p)
	if m := checks.Find(`(?:configured Python interpreter version \(|CPython )3\.(\d+)`, out); m != nil {
		now = checks.Atoi(m[1]) // uv's, which can be another than the one on PATH
	}
	for round := 0; round < 3 && now > oldestPython; round++ {
		specs := blocked(out)
		if len(specs) == 0 {
			return false
		}
		pip := []string{py, "-m", "pip"}
		if uvProject {
			pip = []string{"uv", "pip"}
		}
		here := pythonsHere()
		best := aPython{}
		for n := now - 1; n >= oldestPython && n >= now-6; n-- {
			if best.minor > 0 && here[n] == nil {
				continue // the newest that fits will do, unless an older one is here already
			}
			if !readyMade(pip, specs, n) {
				continue
			}
			best = aPython{n, here[n]}
			if best.cmd != nil {
				break
			}
		}
		if best.minor == 0 {
			return false
		}
		v := fmt.Sprintf("Python 3.%d", best.minor)
		plan.UpSay(p, "install", term.Dim(fmt.Sprintf("  checked  %s has a ready-made file for %s, and none for the 3.%d in use", strings.Join(specs, ", "), v, now)))
		q, uv := fmt.Sprintf("%s: install again with %s?", p.Name, v), "uv"
		switch {
		case best.cmd != nil && uvProject:
			q += " It makes .venv again"
		case best.cmd != nil:
			q += " It's on this computer. It makes " + filepath.Base(p.Venv) + " again"
		default:
			q += " It downloads that Python with uv, for you alone: the one you have stays as it is. It makes " + filepath.Base(p.Venv+"/.venv") + " again"
		}
		if term.Questions.Confirm(q) != term.Yes {
			plan.UpSay(p, "install", fmt.Sprintf("  try      %s: uv venv --python 3.%d, then install again", v, best.minor))
			return false
		}
		if best.cmd == nil && !checks.Has("uv") {
			if uv = getUV(p, py); uv == "" {
				return false
			}
		}
		if uvProject {
			p.Env = setVar(p.Env, "UV_PYTHON", "3."+strconv.Itoa(best.minor))
		} else {
			make := append(append([]string{}, best.cmd...), "-m", "venv", "--clear", p.Venv)
			if best.cmd == nil {
				make = []string{uv, "venv", "--clear", "--seed", "--python", "3." + strconv.Itoa(best.minor), p.Venv}
			}
			plan.UpSay(p, "install", strings.Join(make, " "))
			if said, err := checks.Quiet(5*time.Minute, nil, make[0], make[1:]...); err != nil {
				plan.UpSay(p, "install", term.Red("that didn't work: ")+lastSaid(said, err))
				return false
			}
		}
		plan.UpSay(p, "install", p.Install)
		var err error
		if out, err = stepOutAs(p, "install", p.Install); err == nil {
			return true
		}
		now = best.minor
	}
	return false
}

func lastSaid(out string, err error) string {
	if l := strings.Split(strings.TrimSpace(out), "\n"); l[len(l)-1] != "" {
		return l[len(l)-1]
	}
	if err == nil {
		return "it said nothing"
	}
	return err.Error()
}

// getUV puts uv in unbotch's own folder, with the pip that's here, and gives its path. uv is one
// program that can download any Python.
func getUV(p *plan.UpPart, py string) string {
	dir := filepath.Join(plan.ConfigDir(), "tools", "uv")
	at := func() string {
		for _, f := range []string{filepath.Join(dir, "bin", "uv"), filepath.Join(dir, "bin", "uv.exe"), filepath.Join(dir, "Scripts", "uv.exe")} {
			if checks.Exists(f) {
				return f
			}
		}
		return ""
	}
	if f := at(); f != "" {
		return f
	}
	plan.UpSay(p, "install", "getting uv, kept in "+dir)
	out, err := checks.Quiet(5*time.Minute, nil, py, "-m", "pip", "install", "-q", "--target", dir, "uv")
	if f := at(); f != "" {
		return f
	}
	plan.UpSay(p, "install", term.Red("couldn't get uv: ")+lastSaid(out, err))
	return ""
}
