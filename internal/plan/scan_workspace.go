package plan

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// A workspace's app often uses its libraries as built files (dist/index.js), which a fresh clone
// doesn't have: "Failed to resolve entry for package @shop/ui". They have to be built first.

// watchers rebuild a library when it changes, and start nothing.
var watchers = regexp.MustCompile(`^\s*(?:(?:rimraf|rm|mkdir|cross-env|del-cli|shx)\b[^&|;]*&&\s*)*(?:(?:vite|vp|rollup|tsup|tsdown|tsc|vue-tsc|unbuild|babel|swc|esbuild|microbundle|bunchee|father|ng-packagr|ng\s+build|svelte-package|dts|tsdx|obuild|pkgroll|parcel)\b[^&|;]*(?:--watch|\s-w|--stub)\b[^&|;]*|(?:dts|tsdx|microbundle|parcel|swc|kit)\s+watch\b[^&|;]*|prisma\s+(?:migrate|generate|studio|db)\b[^&|;]*)$`)

// passesOn is a script that is another script of the package, with more arguments: pnpm build --watch.
var passesOn = regexp.MustCompile(`^\s*(?:npm run|yarn run|yarn|pnpm run|pnpm|bun run)\s+([\w:.-]+)((?:\s+[^&|;]*)?)$`)

// startsNothing says whether a dev script only rebuilds a library or runs a database tool.
func startsNothing(pkg *nodePkg, name string) bool {
	text := pkg.Scripts[name]
	for i := 0; i < 5; i++ {
		m := passesOn.FindStringSubmatch(text)
		if m == nil || pkg.Scripts[m[1]] == "" {
			break
		}
		text = pkg.Scripts[m[1]] + strings.Replace(m[2], " -- ", " ", 1)
	}
	return watchers.MatchString(text)
}

// entryOf is the file another package gets when it imports the one in dir, or "" when the
// package.json doesn't say.
func entryOf(root, dir string) string {
	var p struct {
		Main    string          `json:"main"`
		Module  string          `json:"module"`
		Exports json.RawMessage `json:"exports"`
	}
	if json.Unmarshal([]byte(readIn(root, dir, "package.json")), &p) != nil {
		return ""
	}
	var pick func(raw json.RawMessage) string
	pick = func(raw json.RawMessage) string {
		var s string
		if json.Unmarshal(raw, &s) == nil {
			return s
		}
		var m map[string]json.RawMessage
		if json.Unmarshal(raw, &m) != nil {
			return ""
		}
		for _, k := range []string{".", "development", "browser", "module", "import", "node", "default", "require", "svelte"} {
			if f := pick(m[k]); f != "" {
				return f
			}
		}
		return ""
	}
	if f := pick(p.Exports); f != "" {
		return f
	}
	if p.Module != "" {
		return p.Module
	}
	return p.Main
}

// unbuilt says whether a workspace package is used as files its build makes, which aren't there.
func unbuilt(root, dir string, pkg *nodePkg) bool {
	if pkg.Scripts["build"] == "" {
		return false
	}
	f := entryOf(root, dir)
	if f == "" || strings.Contains(f, "*") {
		return false
	}
	for _, try := range []string{f, f + ".js", f + ".ts", f + "/index.js"} {
		if ExistsIn(root, dir, try) {
			return false
		}
	}
	return true
}

// buildLibraries gives the apps of a workspace the build of the libraries they use.
func buildLibraries(root string, pl *Plan) {
	top := ReadJSONPkg(filepath.Join(root, "package.json"))
	pnpm := ExistsIn(root, ".", "pnpm-workspace.yaml")
	if top == nil || !pnpm && len(top.Workspaces) == 0 {
		return
	}
	dirOf, pkgs := map[string]string{}, map[string]*nodePkg{}
	for _, d := range projectDirs(root) {
		if d == "." {
			continue
		}
		if p := ReadJSONPkg(filepath.Join(root, d, "package.json")); p != nil && p.Name != "" && dirOf[p.Name] == "" {
			dirOf[p.Name], pkgs[p.Name] = d, p
		}
	}
	for _, p := range pl.Parts {
		me := ReadJSONPkg(filepath.Join(root, p.Folder, "package.json"))
		if p.script == "" || p.Folder == "." || me == nil || me.Name == "" {
			continue
		}
		var order []string // the libraries, each after those it uses itself
		seen := map[string]bool{me.Name: true}
		var visit func(q *nodePkg)
		visit = func(q *nodePkg) {
			deps := q.AllDeps()
			for _, name := range sortedDeps(deps) {
				if seen[name] || dirOf[name] == "" {
					continue
				}
				seen[name] = true
				visit(pkgs[name])
				if unbuilt(root, dirOf[name], pkgs[name]) {
					order = append(order, name)
				}
			}
		}
		visit(me)
		if len(order) == 0 {
			continue
		}
		cmd := ""
		if pnpm {
			cmd = `pnpm --filter "` + me.Name + `^..." run build`
		} else {
			up, err := filepath.Rel(filepath.Join(root, p.Folder), root)
			if err != nil {
				continue
			}
			var each []string
			for _, n := range order {
				each = append(each, "npm --prefix "+filepath.ToSlash(filepath.Join(up, dirOf[n]))+" run build")
			}
			cmd = strings.Join(each, " && ")
		}
		why := strings.Join(order, ", ") + " is used as built files"
		if len(order) > 1 {
			why = strings.Join(order, ", ") + " are used as built files"
		}
		if p.Build != "" {
			cmd += " && " + p.Build
			why += "; " + p.Why["build"]
		}
		p.Build = cmd
		p.guess("build", why)
	}
}

func sortedDeps(m map[string]string) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
