package services

import (
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/pritam-ago/unbotch/internal/checks"
	"github.com/pritam-ago/unbotch/internal/plan"
)

// A new database has to accept the app's own login and hold the database it opens, or the app
// starts only to be told that its role or its database doesn't exist. These read both from where
// the need was found: an address, or the settings beside it.

var (
	atLine   = regexp.MustCompile(`^(\S.*?):(\d+)(?: (\w+).*)?$`)
	withVar  = regexp.MustCompile(`\$\{([\w.]+)(?::-?([^{}]*))?\}`)
	inURL    = regexp.MustCompile(`(?i)\b[a-z][a-z0-9+.-]*://(?:([^:@/\s'"]*)(?::([^@\s'"]*))?@)?[\w.\[\]:,-]+(?:/([\w.-]+))?(?:\?([^\s'"` + "`" + `]*))?`)
	goMySQL  = regexp.MustCompile(`([\w.-]+)(?::([^@\s"'` + "`" + `]*))?@tcp\([^)]*\)/([\w-]+)`)
	dsnUser  = regexp.MustCompile(`\buser=([^\s"'` + "`" + `;&]+)`)
	dsnPass  = regexp.MustCompile(`\bpassword=([^\s"'` + "`" + `;&]+)`)
	dsnDB    = regexp.MustCompile(`\bdbname=([^\s"'` + "`" + `;&]+)`)
	justText = regexp.MustCompile(`^[^\s(){}$<>\[\]]+$`)
)

// besideKey matches a setting by the end of its name, as .env, YAML, JSON, TOML, properties and
// code write it: DB_USER=shop, user: shop, "user": "shop", getEnv("DB_USER", "shop").
func besideKey(name string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)(?:^|[\s"'._-]|\b\w+_|\bPG)` + name + `(?:"\s*,|'\s*,|["']?\s*(?:=>|[:=]))\s*(?:"([^"]*)"|'([^']*)'|([^\s,#"'()]+)(\()?)`)
}

var loginKeys = [3]*regexp.Regexp{
	besideKey(`(?:user(?:_?name)?|uid)`),
	besideKey(`(?:pass(?:word|wd)?|pwd)`),
	besideKey(`(?:db_?name|database(?:_?name)?|db|dbname)`),
}

// loginBeside is how many lines away a setting still belongs to the address.
const loginBeside = 8

// appLogin is the login and the database name the app will use, each "" when nothing says.
func appLogin(root string, n plan.Need) (user, pass, db string) {
	at := n.From
	if n.Login != "" {
		at = n.Login
	}
	m := atLine.FindStringSubmatch(at)
	if m == nil {
		return "", "", ""
	}
	file, here := filepath.Join(root, filepath.FromSlash(m[1])), checks.Atoi(m[2])-1
	lines := checks.ReadLines(file)
	if here < 0 || here >= len(lines) {
		return "", "", ""
	}
	env := checks.ParseEnvFile(filepath.Join(filepath.Dir(file), ".env"))
	fill := func(l string) string {
		return withVar.ReplaceAllStringFunc(l, func(v string) string {
			m := withVar.FindStringSubmatch(v)
			if e := env[m[1]]; e != "" {
				return e
			}
			return m[2]
		})
	}
	l := fill(lines[here])
	plain := func(s string) string {
		if u, err := url.QueryUnescape(s); err == nil && strings.Contains(s, "%") {
			return u
		}
		return s
	}
	if u := inURL.FindStringSubmatch(l); u != nil {
		user, pass, db = plain(u[1]), plain(u[2]), u[3]
		if q, err := url.ParseQuery(u[4]); err == nil {
			user, pass = orElse(user, q.Get("user")), orElse(pass, q.Get("password"))
		}
	} else if u := goMySQL.FindStringSubmatch(l); u != nil {
		user, pass, db = u[1], u[2], u[3]
	} else if dsnDB.MatchString(l) || dsnUser.MatchString(l) {
		for i, re := range []*regexp.Regexp{dsnUser, dsnPass, dsnDB} {
			if u := re.FindStringSubmatch(l); u != nil {
				*[]*string{&user, &pass, &db}[i] = u[1]
			}
		}
	}
	isEnv := strings.HasPrefix(filepath.Base(file), ".env")
	if user != "" || isEnv && inURL.MatchString(l) {
		return user, pass, db // the address says who logs in: what's beside it is someone else's
	}
	prefix := ""
	if isEnv {
		key, _, _ := strings.Cut(strings.TrimPrefix(strings.TrimSpace(l), "export "), "=")
		prefix, _, _ = strings.Cut(key, "_")
	}
	near := func(re *regexp.Regexp) string {
		best, far := "", loginBeside+1
		for i := max(0, here-loginBeside); i < min(len(lines), here+loginBeside+1); i++ {
			d := max(i-here, here-i)
			if d >= far || !strings.HasPrefix(strings.TrimPrefix(strings.TrimSpace(lines[i]), "export "), prefix) {
				continue
			}
			for _, m := range re.FindAllStringSubmatch(fill(lines[i]), -1) {
				if v := m[1] + m[2] + m[3]; m[4] == "" && justText.MatchString(v) && !strings.Contains(v, "://") && !strings.Contains(v, "env.") {
					best, far = strings.Trim(v, `"';`), d
				}
			}
		}
		return best
	}
	user, pass, db = near(loginKeys[0]), orElse(pass, near(loginKeys[1])), orElse(db, near(loginKeys[2]))
	return user, pass, db
}
