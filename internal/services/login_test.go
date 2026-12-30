package services

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pritam-ago/unbotch/internal/plan"
)

// The login and database a new container gets come from wherever the app keeps them.
func TestAppLogin(t *testing.T) {
	for name, c := range map[string]struct {
		file, text string
		names      []string
		want       string // user|pass|db
	}{
		"spring":      {"src/main/resources/application.properties", "server.port=8080\nspring.datasource.url=jdbc:postgresql://localhost:5432/codesage\nspring.datasource.username=sage\nspring.datasource.password=s3cret\n", nil, "sage|s3cret|codesage"},
		"spring vars": {"src/main/resources/application.yml", "spring:\n  datasource:\n    url: ${DB_URL:jdbc:postgresql://localhost:5432/shop}\n    username: ${DB_USER:app}\n    password: ${DB_PASS:pw}\n", nil, "app|pw|shop"},
		"yaml":        {"config/config.yaml", "app:\n  name: store\ndatabase:\n  host: localhost\n  port: 5432\n  user: storeuser\n  password: \"pw1\"\n  dbname: store\n", nil, "storeuser|pw1|store"},
		"env parts":   {".env", "APP_NAME=x\nDB_HOST=localhost\nDB_PORT=5432\nDB_USER=kite\nDB_PASSWORD=pw2\nDB_NAME=kitedb\n", nil, "kite|pw2|kitedb"},
		"env no port": {".env", "APP_NAME=x\nDB_HOST=localhost\nDB_USER=kite\nDB_PASSWORD=pw2\nDB_NAME=kitedb\nMAIL_USER=other\n", []string{"postgres"}, "kite|pw2|kitedb"},
		"env url":     {".env", "DATABASE_URL=postgresql://localhost:5432/only\nSMTP_USER=mail\n", nil, "||only"},
		"go defaults": {"db.go", "package main\n\nvar (\n\tuser = getEnv(\"DB_USER\", \"gopher\")\n\tpass = getEnv(\"DB_PASSWORD\", \"pw3\")\n\tname = getEnv(\"DB_NAME\", \"burrow\")\n)\n", []string{"postgres"}, "gopher|pw3|burrow"},
		"go address":  {"db.go", "package main\n\nvar dsn = \"postgres://a:b@localhost:5432/c?sslmode=disable\"\n", nil, "a|b|c"},
		"nothing":     {"db.go", "package main\n", []string{"postgres"}, "||"},
	} {
		root := t.TempDir()
		f := filepath.Join(root, c.file)
		os.MkdirAll(filepath.Dir(f), 0o755)
		os.WriteFile(f, []byte(c.text), 0o644)
		ns := plan.FindNeeds(root, ".", c.names, nil)
		if len(ns) != 1 || ns[0].Service != "postgres" {
			t.Errorf("%s: needs %+v", name, ns)
			continue
		}
		u, p, d := appLogin(root, ns[0])
		if got := u + "|" + p + "|" + d; got != c.want {
			t.Errorf("%s: %q, not %q (%+v)", name, got, c.want, ns[0])
		}
	}
}
