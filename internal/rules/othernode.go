package rules

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/pritam-ago/unbotch/internal/checks"
	"github.com/pritam-ago/unbotch/internal/plan"
)

// An old project often needs the Node of its time, and a new one a newer Node than the one here.
// Node is in npm's registry as one file, so the run can have its own, kept in unbotch's folder:
// the computer's Node stays as it is.

// onlyOldNode are errors of code that a later Node broke, with the last version it works with.
var onlyOldNode = []struct {
	re    *checks.Re
	major int
	say   string
}{
	{checks.Rx(`ReferenceError: primordials is not defined`), 10, "gulp 3 and the graceful-fs it brings stopped working in Node 12"},
	{checks.Rx("[/\\\\]node_modules[/\\\\]fibers[/\\\\]|`node-fibers`"), 14, "fibers stopped working in Node 16"},
}

// oldNodeCode says that the code, not the project, is what a newer Node broke.
func oldNodeCode(t *Target, r *Result) *checks.Diagnosis {
	for _, o := range onlyOldNode {
		if v := nodeVersionNow(); o.re.MatchString(r.Out) && checks.Atoi(checks.Pat(`^\d+`).FindString(v)) > o.major {
			d := &checks.Diagnosis{Cause: o.say + ", and this is Node " + v}
			d.Advise("update the package that uses it, or run the project with Node %d", o.major)
			return d
		}
	}
	return nil
}

// sassNode are node-sass's versions with the newest Node each one works with.
var sassNode = map[string]int{"4.9": 10, "4.10": 11, "4.11": 11, "4.12": 12, "4.13": 13, "4.14": 14, "5.0": 14, "6.0": 16, "7.0": 16, "8.0": 18, "9.0": 20}

var (
	sassBroke    = checks.Rx(`Node Sass does not yet support your current environment|node_modules[/\\]node-sass[/\\]|node-sass@[\d.]+ (?:postinstall|install)`)
	nativeBroke  = checks.Rx(`gyp ERR! |NODE_MODULE_VERSION|nan\.h`)
	wantedByYarn = checks.Rx(`The engine "node" is incompatible with this module\. Expected version "([^"]+)"`)
	wantedByCLI  = checks.Rx(`(?i)requires a minimum Node\.js version of (?:either )?([^\n]+?)\.?\s*\n|Node\.js version "([^"\n]+)" is required`)
)

// majorFor is the Node to get for a range like ">=18 <21" or "14.x": the newest long-term one
// it allows, or the very one it names. 0 when it can't be read.
func majorFor(rng string) int {
	rng = strings.ReplaceAll(rng, "v", "")
	rng = checks.Pat(`,\s*(?:or\s)?|\sor\s`).ReplaceAllString(rng, " || ")
	rng = checks.Pat(`(>=|<=|>|<|=|\^|~)\s+`).ReplaceAllString(rng, "$1")
	for _, n := range []int{24, 22, 20, 18, 16, 14, 12, 10, 8, 23, 21, 19, 17, 15, 13, 11, 9} {
		for _, alt := range strings.Split(rng, "||") {
			parts := strings.Fields(alt)
			ok := len(parts) > 0
			for _, p := range parts {
				m := checks.Pat(`^(>=|<=|>|<|=|\^|~)?(\d+)(?:\.(\d+))?`).FindStringSubmatch(p)
				if m == nil {
					ok = false
					break
				}
				v := checks.Atoi(m[2])
				switch m[1] {
				case ">=":
					ok = ok && n >= v
				case ">":
					ok = ok && (n > v || n == v && m[3] != "")
				case "<":
					ok = ok && (n < v || n == v && checks.Atoi(m[3]) > 0)
				case "<=":
					ok = ok && n <= v
				default:
					ok = ok && n == v
				}
			}
			if ok {
				return n
			}
		}
	}
	return 0
}

// projectNode is the Node the project says it's for, and where it says so. It looks up from here
// to the project's top.
func projectNode() (string, string) {
	top := os.Getenv("UNBOTCH_ROOT")
	for d, i := ".", 0; i < 5; d, i = filepath.Join(d, ".."), i+1 {
		for _, f := range []string{".nvmrc", ".node-version"} {
			if l := checks.ReadLines(filepath.Join(d, f)); len(l) > 0 {
				if m := checks.Pat(`^v?(\d+(?:\.[\d.]+)?)\s*$`).FindStringSubmatch(strings.TrimSpace(l[0])); m != nil {
					return m[1], filepath.ToSlash(filepath.Join(d, f))
				}
			}
		}
		if p := plan.ReadJSONPkg(filepath.Join(d, "package.json")); p != nil && p.Engines["node"] != "" {
			return p.Engines["node"], filepath.ToSlash(filepath.Join(d, "package.json")) + `'s "engines"`
		}
		abs, err := filepath.Abs(d)
		if err != nil || abs == top || checks.Exists(filepath.Join(d, ".git")) || top == "" && i > 1 {
			break
		}
	}
	return "", ""
}

// wantedNode is the Node this failure asks for, and why; 0 when it isn't about Node's version.
func wantedNode(out string) (int, string) {
	asks := func(want string) (int, string) {
		return majorFor(want), "it asks for Node " + strings.TrimSpace(want)
	}
	for _, re := range []*checks.Re{wantedByYarn, wantedByCLI} {
		if m := re.FindStringSubmatch(out); m != nil && majorFor(strings.Join(m[1:], "")) > 0 {
			return asks(strings.Join(m[1:], ""))
		}
	}
	if t := npmErrorText(out); strings.Contains(t, "EBADENGINE") {
		if m := npmEngineReq.FindStringSubmatch(t); m != nil && majorFor(m[1]) > 0 {
			return asks(m[1])
		}
	}
	if strings.Contains(out, "ERR_PNPM_UNSUPPORTED_ENGINE") && !strings.Contains(out, "Your pnpm version") {
		if m := pnpmEngineReq.FindStringSubmatch(out); m != nil && majorFor(m[1]) > 0 {
			return asks(m[1])
		}
	}
	said, where := projectNode()
	fits := func(max int) bool { n := majorFor(said); return n > 0 && n <= max }
	for _, o := range onlyOldNode {
		if o.re.MatchString(out) {
			if fits(o.major) {
				return majorFor(said), o.say + "; " + where + " says " + said
			}
			return o.major, o.say
		}
	}
	if sassBroke.MatchString(out) {
		version := ""
		if m := checks.Find(`node-sass(?:@|/v)(\d+\.\d+)`, out); m != nil {
			version = m[1]
		} else if p := plan.ReadJSONPkg(filepath.Join("node_modules", "node-sass", "package.json")); p != nil {
			if m := checks.Find(`^(\d+\.\d+)`, p.Version); m != nil {
				version = m[1]
			}
		} else if p := plan.ReadJSONPkg("package.json"); p != nil { // npm takes away what it couldn't install
			if m := checks.Find(`^[~^]?v?(\d+\.\d+)`, p.AllDeps()["node-sass"]); m != nil {
				version = m[1]
			}
		}
		if n := sassNode[version]; n > 0 {
			why := fmt.Sprintf("node-sass %s works with Node %d at the newest", version, n)
			if fits(n) {
				return majorFor(said), why
			}
			return n - n%2, why // the long-term one
		}
	}
	have := checks.Atoi(checks.Pat(`^\d+`).FindString(nodeVersionNow()))
	if said != "" && have > 0 && nativeBroke.MatchString(out) {
		if n := majorFor(said); n > 0 && n < have {
			return n, where + " says " + said
		}
	}
	return 0, ""
}

// OtherNode is the fix for a failure that's about Node's version: this run, and what follows it
// under unbotch up, gets another one. Nil when the failure says nothing of that, or that Node is
// the one here.
func OtherNode(t *Target, out string) *checks.Fix {
	major, why := wantedNode(out)
	return nodeFix(t, major, why)
}

func nodeFix(t *Target, major int, why string) *checks.Fix {
	if major == 0 || !checks.Has("npm") || nodePackage(major) == "" || fmt.Sprint(major) == checks.Pat(`^\d+`).FindString(nodeVersionNow()) {
		return nil
	}
	return &checks.Fix{Desc: fmt.Sprintf("use Node %d for this (%s)", major, why),
		Does:  "downloads Node from npm into unbotch's own folder. The Node you have stays as it is",
		Keep:  fmt.Sprintf("install Node %d with nvm, fnm or volta, which can switch for each project", major),
		Apply: func() error { return useNode(t, major) }}
}

// nodePackage is the npm package with Node's program for this system, or "" when it has none.
func nodePackage(major int) string {
	system := map[string]string{"linux": "linux", "darwin": "darwin", "windows": "win"}[runtime.GOOS]
	arch := map[string]string{"amd64": "x64", "arm64": "arm64"}[runtime.GOARCH]
	if arch == "arm64" && (system == "win" || system == "darwin" && major < 16) {
		arch = "x64" // the system runs it itself
	}
	if system == "" || arch == "" {
		return ""
	}
	return "node-" + system + "-" + arch
}

// nodeTools are the package managers that work with an older Node: today's want a newer one.
func nodeTools(major int) []string {
	switch {
	case major <= 14:
		return []string{"npm@6", "pnpm@6"}
	case major <= 16:
		return []string{"npm@8", "pnpm@8"}
	case major <= 20:
		return []string{"npm@10", "pnpm@9"}
	}
	return nil
}

func useNode(t *Target, major int) error {
	dir := filepath.Join(plan.ConfigDir(), "tools", fmt.Sprintf("node-%d", major))
	pkg := nodePackage(major)
	bins := []string{filepath.Join(dir, "node_modules", pkg, "bin"), filepath.Join(dir, "node_modules", ".bin")}
	exe := filepath.Join(bins[0], "node")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	if !checks.Exists(exe) {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		get := append([]string{"install", "--silent", "--no-audit", "--no-fund", "--force", "--prefix", dir, fmt.Sprintf("%s@%d", pkg, major)}, nodeTools(major)...)
		if err := checks.Loud("npm", get...); err != nil {
			return err
		}
		if !checks.Exists(exe) {
			return fmt.Errorf("npm didn't bring Node %d for this system", major)
		}
	}
	path := pathOf(t.Env)
	if path == "" {
		path = os.Getenv("PATH")
	}
	t.Env = append(t.Env, "PATH="+strings.Join(append(bins, path), string(os.PathListSeparator)))
	return nil
}

// pathOf is the PATH that settings give, "" when they don't.
func pathOf(env []string) string {
	path := ""
	for _, e := range env {
		if v, ok := strings.CutPrefix(e, "PATH="); ok {
			path = v
		}
	}
	return path
}

// Program is the file to start for name: a fix can have put another PATH in t's settings.
func (t *Target) Program(name string) string {
	if strings.ContainsAny(name, `/\`) {
		return name
	}
	for _, d := range filepath.SplitList(pathOf(t.Env)) {
		if f, err := exec.LookPath(filepath.Join(d, name)); err == nil {
			return f
		}
	}
	return name
}
