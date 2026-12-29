package plan

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/pritam-ago/unbotch/internal/checks"
)

var (
	viteServer = regexp.MustCompile(`(?m)^\s*server\s*:\s*\{`)
	// port: 3001, or port: Number(env.VITE_APP_PORT || 3000)
	vitePort = regexp.MustCompile(`^\s*port\s*:\s*(?:(?:Number|parseInt)\(\s*)?(?:(?:\w+\.)+(\w+)\s*(?:\|\||\?\?)\s*)?['"]?(\d{2,5})`)
)

// vitePortOf reads the dev server's port from vite.config: a number, or a setting from the .env
// files Vite loads, which can sit in a folder above.
func vitePortOf(root, dir string) (int, string) {
	for _, ext := range []string{"ts", "js", "mts", "mjs", "cts", "cjs"} {
		name := "vite.config." + ext
		src := readIn(root, dir, name)
		loc := viteServer.FindStringIndex(src)
		if loc == nil {
			continue
		}
		line := strings.Count(src[:loc[1]], "\n")
		for i, l := range strings.Split(src[loc[1]:], "\n") {
			if strings.HasPrefix(strings.TrimSpace(l), "}") && i > 0 && len(l)-len(strings.TrimLeft(l, " \t")) <= indentAt(src, loc[0]) {
				break // the end of server: { }
			}
			m := vitePort.FindStringSubmatch(l)
			if m == nil {
				if i > 0 {
					continue
				}
				if m = vitePort.FindStringSubmatch(strings.TrimSpace(l)); m == nil {
					continue
				}
			}
			at := fmt.Sprintf("%s:%d", filepath.ToSlash(filepath.Join(dir, name)), line+i+1)
			if m[1] != "" {
				if n, f := envUp(root, dir, m[1]); n > 0 {
					return n, f + " " + m[1] + ", read in " + at
				}
			}
			return checks.Atoi(m[2]), at
		}
	}
	return 0, ""
}

// vitePortFor is vitePortOf for a script that runs Vite's dev server.
func vitePortFor(root, dir, script string) (int, string) {
	if !regexp.MustCompile(`(?:^|[\s&;|])vite(?:\s|$)`).MatchString(script) || strings.Contains(script, "concurrently") {
		return 0, ""
	}
	return vitePortOf(root, dir)
}

func indentAt(src string, at int) int {
	l := src[at:]
	l = strings.TrimLeft(l, "\n")
	return len(l) - len(strings.TrimLeft(l, " \t"))
}

// envUp finds a number set in the development .env files of dir, or of the folders above it.
func envUp(root, dir, key string) (int, string) {
	for d := filepath.ToSlash(dir); ; d = filepath.ToSlash(filepath.Dir(d)) {
		for _, f := range envFilesOf {
			if n := checks.Atoi(checks.ParseEnvFile(filepath.Join(root, d, f))[key]); n > 0 {
				return n, filepath.ToSlash(filepath.Join(d, f))
			}
		}
		if d == "." || d == "/" {
			return 0, ""
		}
	}
}

// composePorts fills in what a compose file knows about the project's own parts: the port a part
// serves on, when only a framework's default was known, and which parts it waits for.
func composePorts(root string, pl *Plan) {
	files := ComposeFiles(root, ".")
	if len(files) == 0 || len(pl.Parts) < 2 {
		return
	}
	svcs := ReadCompose(files[0])
	name := filepath.Base(files[0])
	partOf := map[string]*Part{}
	for _, s := range svcs {
		var match *Part
		n := 0
		for _, p := range pl.Parts {
			base := filepath.Base(p.Folder)
			if p.Folder != "." && s.Service == "" && (base == s.Name || strings.HasSuffix(base, "-"+s.Name)) {
				match, n = p, n+1
			}
		}
		if n == 1 {
			partOf[s.Name] = match
		}
	}
	for _, s := range svcs {
		p := partOf[s.Name]
		if p == nil {
			continue
		}
		if len(s.Ports) > 0 && s.Ports[0].Target > 0 && strings.HasSuffix(p.Why["port"], "'s default") && s.Ports[0].Target != p.Port {
			p.Port = s.Ports[0].Target
			p.guess("port", fmt.Sprintf("%s:%d, its container's port", name, s.Ports[0].Line))
		}
		for _, d := range s.DependsOn {
			if q := partOf[d]; q != nil && q != p && !checks.Contains(p.After, q.Name) {
				p.After = append(p.After, q.Name)
				p.guess("after", name+" depends_on")
			}
		}
	}
	if loops(pl.Parts) { // never write an order unbotch up can't follow
		for _, p := range pl.Parts {
			if p.Why["after"] == name+" depends_on" {
				p.After = nil
				delete(p.Why, "after")
			}
		}
	}
}

// loops says whether parts wait for each other in a circle.
func loops(parts []*Part) bool {
	by := map[string]*Part{}
	for _, p := range parts {
		by[p.Name] = p
	}
	state := map[string]int{}
	var visit func(n string) bool
	visit = func(n string) bool {
		if state[n] == 1 {
			return true
		}
		if by[n] == nil || state[n] == 2 {
			return false
		}
		state[n] = 1
		for _, a := range by[n].After {
			if visit(a) {
				return true
			}
		}
		state[n] = 2
		return false
	}
	for _, p := range parts {
		if visit(p.Name) {
			return true
		}
	}
	return false
}
