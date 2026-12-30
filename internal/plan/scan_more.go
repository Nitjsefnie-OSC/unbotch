package plan

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/pritam-ago/unbotch/internal/checks"
)

// What a plan for a whole project needs beyond its folders one by one: which of a tutorial's
// copies is the finished one, steps two parts share, a port only the README tells.

// copyOf are the folders of a guide or course that keep the same program at two moments: the one
// to run is the finished one.
var copyOf = []struct{ early, done *regexp.Regexp }{
	{regexp.MustCompile(`(?i)^(?:initial|start|starter|starting-point|begin|before)(?:[-_].+)?$`), regexp.MustCompile(`(?i)^(?:complete|completed|final|finished|finish|end|after|solution)$`)},
}

// leaveOutCopies keeps a guide's finished program and leaves out where it starts from, and the
// same program in other languages (complete-kotlin beside complete).
func leaveOutCopies(pl *Plan) {
	for _, c := range copyOf {
		done, early := map[string]string{}, map[string]bool{}
		for _, p := range pl.Parts {
			up, base := filepath.ToSlash(filepath.Dir(p.Folder)), filepath.Base(p.Folder)
			if c.done.MatchString(base) {
				done[up] = base
			}
			early[up] = early[up] || c.early.MatchString(base)
		}
		var keep []*Part
		for _, p := range pl.Parts {
			up, base := filepath.ToSlash(filepath.Dir(p.Folder)), filepath.Base(p.Folder)
			d := done[up]
			if d != "" && early[up] && base != d && (c.early.MatchString(base) || strings.HasPrefix(base, d+"-") || strings.HasPrefix(base, d+"_")) {
				pl.Examples = append(pl.Examples, p.Folder)
				continue
			}
			keep = append(keep, p)
		}
		pl.Parts = keep
	}
}

// sharedSetup drops a step from a part when an earlier part has the very same one.
func sharedSetup(pl *Plan) {
	seen := map[string]bool{}
	for _, p := range pl.Parts {
		var keep []string
		for _, s := range p.Setup {
			key := s
			if !strings.Contains(s, "../") {
				key = p.Folder + "\n" + p.Name + "\n" + s // only a step for the whole project is shared
			}
			if !seen[key] {
				keep = append(keep, s)
			}
			seen[key] = true
		}
		if p.Setup = keep; len(keep) == 0 {
			delete(p.Why, "setup")
		}
	}
}

// workspaceMigrate is how to apply the migrations of a schema another package of the project
// keeps, from the folder of the part that uses it: the root's own script, or Prisma itself.
func workspaceMigrate(root, dir, schema, install string) (cmd, from string) {
	folder := filepath.ToSlash(filepath.Dir(schema))
	if !ExistsIn(root, folder, "migrations") {
		return "", ""
	}
	up, err := filepath.Rel(filepath.Join(root, dir), root)
	if err != nil {
		return "", ""
	}
	up = filepath.ToSlash(up)
	if pkg := ReadJSONPkg(filepath.Join(root, "package.json")); pkg != nil {
		for _, s := range []string{"prisma:deploy", "db:deploy", "db:migrate:deploy", "prisma:migrate:deploy", "db:migrate", "prisma:migrate"} {
			if pkg.Scripts[s] != "" {
				pm, _, _ := strings.Cut(install, " ")
				if pm == "bun" || pm == "" {
					pm = "npm"
				}
				return pm + " " + installIn(install, up) + " run " + s, fmt.Sprintf("the root's package.json script %q", s)
			}
		}
	}
	to, err := filepath.Rel(filepath.Join(root, dir), filepath.Join(root, schema))
	if err != nil {
		return "", ""
	}
	return "npx prisma migrate deploy --schema " + filepath.ToSlash(to), folder + "/migrations"
}

// ownDatabase is a script that starts a PostgreSQL of its own, inside Node: no server is needed.
var ownDatabase = regexp.MustCompile(`\bpglite-server\b|\bembedded-postgres\b|\bpg-mem\b`)

// bringsDatabase says whether the part's own dev script starts its database.
func bringsDatabase(root, dir string) bool {
	pkg := ReadJSONPkg(filepath.Join(root, dir, "package.json"))
	if pkg == nil {
		return false
	}
	for _, s := range []string{"dev", "start"} {
		if ownDatabase.MatchString(wholeScript(pkg, s, map[string]bool{})) {
			return true
		}
	}
	return false
}

var (
	localPort = regexp.MustCompile(`(?:localhost|127\.0\.0\.1|0\.0\.0\.0):(\d{2,5})\b`)
	pyRunner  = regexp.MustCompile(`^(?:uv run|poetry run|pipenv run) `)
	pyTool    = regexp.MustCompile(`^(?:python3?|flask|alembic|celery|django-admin)\s`)
)

// readmePort gives a part without a port the one the README says, in the line that names it: "run
// the wtfd server and open http://localhost:3000".
func readmePort(root string, pl *Plan) {
	var lines []string
	for _, n := range []string{"README.md", "readme.md", "README.rst", "README"} {
		if s := readIn(root, ".", n); s != "" {
			lines = strings.Split(s, "\n")
			break
		}
	}
	for _, p := range pl.Parts {
		if p.Port > 0 || len(p.Name) < 3 {
			continue
		}
		name := regexp.MustCompile("(?i)(?:^|[\\s`/(\"])" + regexp.QuoteMeta(p.Name) + "[\\s`)\".,:]")
		found, at := 0, 0
		for i, l := range lines {
			m := localPort.FindAllStringSubmatch(l, -1)
			if len(m) == 0 || !name.MatchString(l) || servicePort(m[0][1]) {
				continue
			}
			if n := checks.Atoi(m[0][1]); found == 0 {
				found, at = n, i+1
			} else if found != n {
				found = -1 // it names two
			}
		}
		if found > 0 && !portTaken(pl, found) {
			p.Port = found
			p.guess("port", fmt.Sprintf("README:%d", at))
		}
	}
}

func portTaken(pl *Plan, port int) bool {
	for _, p := range pl.Parts {
		if p.Port == port {
			return true
		}
	}
	return false
}

// listens is Go code that opens a port, or hands one to a framework that does.
var listens = regexp.MustCompile(`\bListen\w*\(|\.Serve(?:TLS)?\(|\.Start(?:TLS|Server)?\(|\.Run\(`)

// goListens says whether a program, or the module's packages it uses, opens a port. A worker's
// config can hold one it never uses.
func goListens(root, dir, modPath, main string) bool {
	seen := map[string]bool{}
	var visit func(pkg string) bool
	visit = func(pkg string) bool {
		if seen[pkg] {
			return false
		}
		seen[pkg] = true
		fs, _ := filepath.Glob(filepath.Join(escapeGlob(filepath.Join(root, dir, pkg)), "*.go"))
		for _, f := range fs {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			src := readIn(root, filepath.Join(dir, pkg), filepath.Base(f))
			if listens.MatchString(src) {
				return true
			}
			for _, m := range goImportPath.FindAllStringSubmatch(goImportBlock(src), -1) {
				if modPath != "" && strings.HasPrefix(m[1], modPath+"/") && visit(strings.TrimPrefix(m[1], modPath+"/")) {
					return true
				}
			}
		}
		return false
	}
	return visit(main)
}

var goImportPath = regexp.MustCompile(`"([\w./-]+)"`)

var (
	celeryApp    = regexp.MustCompile(`^(\w+)\s*=\s*(?:celery\.)?Celery\(`)
	celeryDjango = regexp.MustCompile(`DJANGO_SETTINGS_MODULE`)
)

// celeryWorker is the second program of a project with Celery: without it, its background tasks
// wait forever. app is the part they belong to.
func celeryWorker(root, dir, deps string, app *Part) *Part {
	if !regexp.MustCompile(`(?m)(?:^|[^\w.-])celery\b`).MatchString(deps) {
		return nil
	}
	f, _, m := GrepIn(root, dir, 3, []string{".py"}, celeryApp)
	if f == "" {
		return nil
	}
	rel, err := filepath.Rel(dir, f)
	if err != nil {
		return nil
	}
	mod := strings.TrimSuffix(strings.ReplaceAll(strings.TrimSuffix(filepath.ToSlash(rel), ".py"), "/", "."), ".__init__")
	name := mod + "." + m[1]
	if celeryDjango.MatchString(readIn(root, ".", f)) && strings.HasSuffix(mod, ".celery") {
		name = strings.TrimSuffix(mod, ".celery") // proj/celery.py: celery finds it by the project's name
	}
	w := &Part{Name: app.Name + "-worker", Folder: dir, Install: app.Install, Run: "celery -A " + name + " worker --loglevel=info"}
	if app.Install != "" {
		w.guess("install", app.Why["install"])
	}
	w.guess("run", "Celery app in "+f)
	for _, n := range app.Needs {
		if n == "redis" || n == "rabbitmq" || databases[n] {
			w.needFrom(n, app.Name+" needs it")
		}
	}
	return w
}

var scriptsPart = regexp.MustCompile(`(?ms)^\[(?:project|tool\.poetry)\.scripts\]\s*\n(.*?)(?:^\[|\z)`)

// projectCommand is the one command pyproject.toml gives the project, or "".
func projectCommand(root, dir string) string {
	m := scriptsPart.FindStringSubmatch(readIn(root, dir, "pyproject.toml"))
	if m == nil {
		return ""
	}
	cmds := regexp.MustCompile(`(?m)^\s*"?([\w.-]+)"?\s*=\s*["'][\w.]+:[\w.]+["']`).FindAllStringSubmatch(m[1], -1)
	if len(cmds) != 1 {
		return ""
	}
	return cmds[0][1]
}

// dbNameIn is the database an address names, like shop in jdbc:mysql://localhost:3306/shop.
var dbNameIn = regexp.MustCompile(`(?i)\b(?:mysql|mariadb|postgres(?:ql)?)://[^\s/"']*/(\w[\w-]*)`)

// dbNamed adds the database's name to where a need was found: the app won't make it itself.
func dbNamed(root string, n Need) string {
	if n.Service != "postgres" && n.Service != "mysql" {
		return n.From
	}
	at := regexp.MustCompile(`^(\S.*?):(\d+)(?: |$)`).FindStringSubmatch(n.From)
	if at == nil {
		return n.From
	}
	lines := strings.Split(readIn(root, ".", at[1]), "\n")
	if i := checks.Atoi(at[2]) - 1; i >= 0 && i < len(lines) {
		if m := dbNameIn.FindStringSubmatch(lines[i]); m != nil && m[1] != "postgres" {
			return n.From + ", its database " + m[1]
		}
	}
	return n.From
}

var pyImport = regexp.MustCompile(`(?m)^(?:import|from)\s+([A-Za-z_]\w*)`)

// PyModule is a file as Python's module name, seen from the folder it has to be started from:
// src/main.py is src.main, or main from src when it imports its neighbours by their bare names.
func PyModule(dir, file string) (mod, from string) {
	file = filepath.ToSlash(filepath.Clean(file))
	name := func(f string) string {
		return strings.TrimSuffix(strings.ReplaceAll(strings.TrimSuffix(f, ".py"), "/", "."), ".__init__")
	}
	at := filepath.ToSlash(filepath.Dir(file))
	if at == "." || filepath.Base(file) == "__init__.py" {
		return name(file), ""
	}
	for _, m := range pyImport.FindAllStringSubmatch(readIn(dir, ".", file), -1) {
		beside := ExistsIn(dir, at, m[1]+".py") || ExistsIn(dir, at, m[1]+"/__init__.py")
		if beside && !ExistsIn(dir, ".", m[1]+".py") && !ExistsIn(dir, ".", m[1]) {
			return name(filepath.Base(file)), at
		}
	}
	return name(file), ""
}
