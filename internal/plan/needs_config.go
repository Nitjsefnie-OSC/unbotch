package plan

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/pritam-ago/unbotch/internal/checks"
)

// Many programs keep their database's address in a settings file of their own, not in .env:
// Spring's application.properties, a Go or Rust program's config.yaml, a Node program's config
// folder. Without reading it, a new database gets the wrong name and login.

var (
	// settingsFile is a settings file used on a developer's machine: not production's or a test's.
	settingsFile = regexp.MustCompile(`(?i)^(?:application|bootstrap|config(?:uration)?|settings|app|default|development|dev|local|conf)(?:[-_.](?:dev|development|local|default|example|sample))?\.(?:properties|ya?ml|toml|json|ini|conf)(?:\.(?:example|sample|dist))?$`)
	settingsDirs = []string{".", "config", "configs", "conf", "etc", "src/main/resources", "src/main/resources/config", "internal/config", "src/config"}
	aComment     = regexp.MustCompile(`^\s*(?:#|//|;|--)`)
	hostKey      = regexp.MustCompile(`(?i)\b[\w.-]*host(?:name)?["']?\s*[:=]\s*["']?(?:\$\{[\w.]+:-?)?(localhost|127\.0\.0\.1)\b`)
	portKey      = regexp.MustCompile(`(?i)\b[\w.-]*port["']?\s*[:=]\s*["']?(?:\$\{[\w.]+:-?)?(\d{2,5})\b`)
)

// settingsNeeds finds the services on this machine that dir's settings files name.
func settingsNeeds(root, dir string, found func(file string, line int, n Need)) {
	dirs := settingsDirs
	if dir != "." && serverFolder.MatchString(filepath.Base(dir)) && !ownProject(root, filepath.Dir(dir)) {
		dirs = append([]string{".."}, dirs...) // backend/ beside a config.yml for the whole project
	}
	for _, d := range dirs {
		es, _ := os.ReadDir(filepath.Join(root, dir, d))
		for _, e := range es {
			if e.IsDir() || !settingsFile.MatchString(e.Name()) {
				continue
			}
			if st, _ := e.Info(); st == nil || st.Size() > 256<<10 {
				continue
			}
			rel := filepath.ToSlash(filepath.Join(d, e.Name()))
			host := -10 // the line a local host was named on
			for i, l := range checks.ReadLines(filepath.Join(root, dir, rel)) {
				if aComment.MatchString(l) {
					continue
				}
				key, _, _ := strings.Cut(l, ":")
				for _, n := range addressesIn(l, key) {
					if !n.Remote {
						found(rel, i+1, n)
					}
				}
				if hostKey.MatchString(l) {
					host = i
				}
				if m := portKey.FindStringSubmatch(l); m != nil && i-host <= 3 {
					if svc := serviceAtPort(checks.Atoi(m[1])); svc != "" {
						found(rel, i+1, Need{Service: svc, Port: checks.Atoi(m[1]), ByPort: true})
					}
				}
			}
		}
	}
}

// serverFolder is what a project calls its server's part.
var serverFolder = regexp.MustCompile(`(?i)^(?:back-?end|server|api)$`)

// ownProject says whether a folder has a program of its own, so its settings file is that one's.
func ownProject(root, dir string) bool {
	for _, f := range []string{"package.json", "go.mod", "pyproject.toml", "requirements.txt", "manage.py", "pom.xml", "build.gradle", "build.gradle.kts", "Cargo.toml", "Gemfile", "composer.json"} {
		if ExistsIn(root, dir, f) {
			return true
		}
	}
	return false
}

// dbSetting is a name or login of a database in a .env file or in a default the code gives,
// like DB_NAME=shop or getEnv("DB_NAME", "shop").
var dbSetting = regexp.MustCompile(`(?i)\b(?:DB|DATABASE|PG|POSTGRES(?:QL)?|MYSQL|MARIADB|SQL|MONGO(?:DB)?)_?(?:USER(?:NAME)?|NAME|DB|DATABASE|PASS(?:WORD)?)["']?\s*(?:=|,)\s*["']?[^\s"',)]`)

// loginAt is where a part's settings name its database's login, when no address holds it:
// "api/.env:3" or "api/config/db.go:12", or "".
func loginAt(root, dir string) string {
	at := func(f string) string {
		for i, l := range checks.ReadLines(filepath.Join(root, dir, f)) {
			if !aComment.MatchString(l) && dbSetting.MatchString(l) {
				return filepath.ToSlash(filepath.Join(dir, f)) + ":" + strconv.Itoa(i+1)
			}
		}
		return ""
	}
	for _, f := range envFilesOf {
		if s := at(f); s != "" {
			return s
		}
	}
	f, l, _ := GrepIn(root, dir, 3, append([]string{".java", ".kt", ".cs", ".rb", ".php"}, sourceExts...), dbDefault)
	if f == "" || testFile.MatchString(filepath.Base(f)) {
		return ""
	}
	return filepath.ToSlash(f) + ":" + strconv.Itoa(l)
}

// dbDefault is dbSetting as code writes it: a quoted name, then a quoted default.
var dbDefault = regexp.MustCompile(`(?i)["'](?:DB|DATABASE|PG|POSTGRES(?:QL)?|MYSQL|MARIADB|SQL)_?(?:USER(?:NAME)?|NAME|DB|DATABASE|PASS(?:WORD)?)["']\s*,\s*["'][^"']+["']`)
