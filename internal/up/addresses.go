package up

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/pritam-ago/unbotch/internal/checks"
	"github.com/pritam-ago/unbotch/internal/plan"
	"github.com/pritam-ago/unbotch/internal/term"
)

// A project's sample settings hold no address for its database: MONGO_URI=your_mongodb_uri, or
// nothing at all. unbotch starts that database here, so it knows the address, and can write it in.

// addressName is a setting that holds a service's whole address, by the end of its name.
var addressName = regexp.MustCompile(`(?i)(?:_|^)(?:url|uri|dsn|conn(?:ection)?(?:_?str(?:ing)?)?|connect|address|string)$|(?:url|uri)$|^(?:mongo(?:db|ose)?|database|db|redis)$`)

// notWhole are settings that hold a part of an address.
var notWhole = regexp.MustCompile(`(?i)(?:user|pass|host|port|name|secret|key|token|(?:^|_)base_?url|api|public|test|shadow|direct|read|replica)`)

// serviceOfName is the service whose address a setting holds, by its name: MONGO_URI, REDIS_URL.
// A name that only says database is for the one database the part uses.
func serviceOfName(name string, needs []string) string {
	if !addressName.MatchString(name) || notWhole.MatchString(name) {
		return ""
	}
	n := strings.ToLower(name)
	named := ""
	for _, k := range [][2]string{{"mongo", "mongodb"}, {"redis", "redis"}, {"rabbit", "rabbitmq"}, {"amqp", "rabbitmq"}, {"postgres", "postgres"}, {"mysql", "mysql"}} {
		if strings.Contains(n, k[0]) {
			named = k[1]
			break
		}
	}
	if named != "" {
		if checks.Contains(needs, named) {
			return named
		}
		return ""
	}
	if !regexp.MustCompile(`^(?:.*_)?(?:db|database|sqlalchemy_database|atlas)(?:_|$)|^dburl$|^dburi$|^(?:uri|connection_?string|conn_?str(?:ing)?)$`).MatchString(n) {
		return ""
	}
	found := ""
	for _, s := range []string{"mongodb", "postgres", "mysql"} {
		if checks.Contains(needs, s) {
			if found != "" {
				return ""
			}
			found = s
		}
	}
	return found
}

var (
	placeholderWord = regexp.MustCompile(`(?i)^["'<\[{]*(?:your|my|x{3,}|\*{3,}|\.{3}|change|replace|put|enter|add|insert|todo|example|string|secret|none|null|some|the|paste|mongo_?(?:db)?[ _-]?(?:ur[il]|connection)|database_?ur[il]|db_?ur[il]|ur[il]|link|here)\b?`)
	placeholderURL  = regexp.MustCompile(`(?i)<[^>]*>|x{3,}|\*{3,}|\byour|\[[a-z][^\]]*\]|\{[a-z][^}]*\}|//(?:user(?:name)?|usr|root|admin|db_?user):(?:pass(?:word)?|pwd|db_?pass(?:word)?)@(?:cluster|host|server|db\.|ep-)|@(?:host(?:name)?|server|cluster(?:0)?(?:\.mongodb\.net|\.example)?|cluster-url)(?:[:/]|$)|\.example\.com`)
)

// noAddress says whether a value is no address yet: nothing, words to replace, or an address with
// words to replace in it.
func noAddress(v string) bool {
	v = strings.TrimSpace(v)
	if v == "" {
		return true
	}
	if _, rest, ok := strings.Cut(v, "://"); ok {
		return rest == "" || placeholderURL.MatchString(v)
	}
	if strings.ContainsAny(v, "/\\") || strings.HasPrefix(v, "sqlite") || strings.HasPrefix(v, "file:") || strings.Contains(v, "localhost") {
		return false
	}
	return placeholderWord.MatchString(v) || regexp.MustCompile(`^[Xx*.\-_]+$`).MatchString(v)
}

// localAddress is where unbotch's own database answers. was keeps the driver an old value names,
// like postgresql+asyncpg.
func localAddress(service, was, db string) string {
	scheme, _, ok := strings.Cut(strings.Trim(was, `"'`), "://")
	pick := func(re, usual string) string {
		if ok && regexp.MustCompile(re).MatchString(scheme) {
			return scheme
		}
		return usual
	}
	switch service {
	case "mongodb":
		return "mongodb://127.0.0.1:27017/" + db
	case "redis":
		return "redis://127.0.0.1:6379"
	case "rabbitmq":
		return "amqp://guest:guest@127.0.0.1:5672"
	case "postgres":
		return pick(`^postgres(?:ql)?(?:\+\w+)?$`, "postgresql") + "://postgres:postgres@127.0.0.1:5432/" + db
	case "mysql":
		return pick(`^mysql(?:\+\w+)?$`, "mysql") + "://app:app@127.0.0.1:3306/" + db
	}
	return ""
}

// dbNameFor is the name of the part's database: its project's, in letters every database takes.
func dbNameFor(p *plan.UpPart) string {
	root := p.Root
	if root == "" {
		root = p.Dir
	}
	n := strings.Trim(regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(strings.ToLower(filepath.Base(root)), "_"), "_")
	if n == "" || n[0] >= '0' && n[0] <= '9' {
		n = "app_" + n
	}
	if len(n) > 40 {
		n = n[:40]
	}
	return strings.Trim(n, "_")
}

func needNames(p *plan.UpPart) []string {
	var out []string
	for _, n := range p.Needs {
		name, _, _ := strings.Cut(n, ":")
		out = append(out, name)
	}
	return out
}

// fillAddresses offers to write the local address of a database into the part's settings, where
// they have a placeholder for it.
func fillAddresses(p *plan.UpPart, env, shown string) {
	have := checks.ParseEnvFile(env)
	needs := needNames(p)
	set := map[string]string{}
	var names []string
	for _, k := range checks.SortedKeys(have) {
		if s := serviceOfName(k, needs); s != "" && noAddress(have[k]) && os.Getenv(k) == "" {
			names = append(names, k)
			set[k] = localAddress(s, have[k], dbNameFor(p))
		}
	}
	if len(names) == 0 {
		return
	}
	list := strings.Join(names, ", ")
	if term.Questions.Confirm(fmt.Sprintf("%s: %s has no address in %s yet. Write in the one on this computer (%s)?", p.Name, shown, list, set[names[0]])) != term.Yes {
		return
	}
	b, err := os.ReadFile(env)
	if err == nil {
		text := string(b)
		for _, k := range names {
			line := regexp.MustCompile(`(?m)^(\s*(?:export\s+)?` + regexp.QuoteMeta(k) + `[ \t]*=)[^\r\n]*`)
			text = line.ReplaceAllString(text, "${1}"+strings.ReplaceAll(set[k], "$", "$$"))
		}
		err = os.WriteFile(env, []byte(text), 0o600)
	}
	if err != nil {
		p.Warn(term.Yellow("couldn't change "+shown+": ") + err.Error())
		return
	}
	plan.UpSay(p, "check", "wrote the address in "+list+" in "+shown+". For a database somewhere else, put its own address there")
}

// readBare finds settings that code reads with nothing to fall back on.
var readBare = regexp.MustCompile(`process\.env\.([A-Z][A-Z0-9_]*)\b(\s*(?:\|\||\?\?|\?\s))?|process\.env\[['"]([A-Z][A-Z0-9_]*)['"]\](\s*(?:\|\||\?\?|\?\s))?|os\.(?:getenv|environ\.get)\(\s*["']([A-Z][A-Z0-9_]*)["']\s*(,)?|os\.environ\[\s*["']([A-Z][A-Z0-9_]*)["']`)

// unsetSettings are the settings the part's code reads that nothing sets, and the code has no
// value of its own for.
func unsetSettings(p *plan.UpPart) []string {
	bare, own := map[string]bool{}, map[string]bool{}
	files := 0
	filepath.WalkDir(p.Dir, func(f string, e os.DirEntry, err error) error {
		if err != nil || files > 1000 {
			return filepath.SkipDir
		}
		if e.IsDir() {
			if f != p.Dir && (checks.NotTheApp[e.Name()] || strings.HasPrefix(e.Name(), ".") || checks.Exists(filepath.Join(f, "package.json"))) {
				return filepath.SkipDir
			}
			return nil
		}
		switch filepath.Ext(f) {
		case ".js", ".mjs", ".cjs", ".ts", ".py":
		default:
			return nil
		}
		files++
		b, _ := os.ReadFile(f)
		for _, m := range readBare.FindAllStringSubmatch(string(b), -1) {
			name, fallback := m[1]+m[3]+m[5]+m[7], m[2]+m[4]+m[6]
			if fallback != "" {
				own[name] = true
			} else {
				bare[name] = true
			}
		}
		return nil
	})
	for _, f := range []string{".env", ".env.local", ".env.development", ".env.development.local", "config/.env", "config/config.env", "config.env", "src/.env"} {
		for k := range checks.ParseEnvFile(filepath.Join(p.Dir, f)) {
			own[k] = true
		}
	}
	if p.Root != "" {
		for k := range checks.ParseEnvFile(filepath.Join(p.Root, ".env")) {
			own[k] = true
		}
	}
	for _, e := range append(os.Environ(), p.Env...) {
		k, _, _ := strings.Cut(e, "=")
		own[k] = true
	}
	var out []string
	for k := range bare {
		if !own[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// giveSettings gives the part, for this run, the addresses and secrets its code asks for and no
// file sets: a project without a sample .env leaves its reader to guess them.
func giveSettings(p *plan.UpPart) {
	if p.Kind != "node" && p.Kind != "python" {
		return
	}
	needs := needNames(p)
	var given []string
	for _, k := range unsetSettings(p) {
		v := ""
		if s := serviceOfName(k, needs); s != "" {
			switch s { // a new container learns a login only from a file: here it has to be the usual one
			case "postgres":
				v = localAddress(s, "", "postgres")
			case "mysql":
			default:
				v = localAddress(s, "", dbNameFor(p))
			}
		} else if ownSecret.MatchString(k) {
			v = "unbotch-local-" + plan.PlanHash(p.Dir + k)[:32] // the same each time, so logins outlive a restart
		}
		if v != "" {
			p.Env = append(p.Env, k+"="+v)
			given = append(given, k)
		}
	}
	if len(given) > 0 {
		plan.UpSay(p, "check", "the code reads "+strings.Join(given, ", ")+", and no file sets "+map[bool]string{true: "it", false: "them"}[len(given) == 1]+": unbotch gives "+map[bool]string{true: "a value", false: "values"}[len(given) == 1]+" for this run, for use on this computer only. To choose your own, put them in .env")
	}
}
