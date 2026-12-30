package plan

import (
	"fmt"
	"strings"
	"testing"

	"github.com/pritam-ago/unbotch/internal/testkit"
)

// brief is a plan in one line: name[folder] run :port (setup) needs.
func brief(pl *Plan) string {
	var out []string
	for _, p := range pl.Parts {
		out = append(out, fmt.Sprintf("%s[%s] %s :%d (%s) %s", p.Name, p.Folder, p.Run, p.Port, strings.Join(p.Setup, "; "), strings.Join(p.Needs, ",")))
	}
	return strings.Join(out, " | ")
}

func TestPlansOfWholeProjects(t *testing.T) {
	const flask = "from flask import Flask\nfrom celery import Celery\napp = Flask(__name__)\n"
	const listen = "package main\nimport \"net/http\"\nfunc main() { http.ListenAndServe(\":\"+port, nil) }\n"
	for name, c := range map[string]struct {
		files     map[string]string
		want, not []string
	}{
		"a guide's two copies": {map[string]string{
			"initial/package.json": `{"name":"a","scripts":{"start":"node a.js"}}`, "initial/a.js": "",
			"complete/package.json": `{"name":"b","scripts":{"start":"node a.js"}}`, "complete/a.js": "",
			"complete-ts/package.json": `{"name":"c","scripts":{"start":"node a.js"}}`, "complete-ts/a.js": "",
		}, []string{"[complete] "}, []string{"[initial]", "[complete-ts]"}},
		"a folder called start alone": {map[string]string{
			"start/package.json": `{"name":"a","scripts":{"start":"node a.js"}}`, "start/a.js": "",
			"web/package.json": `{"name":"b","scripts":{"start":"node a.js"}}`, "web/a.js": "",
		}, []string{"[start] ", "[web] "}, nil},
		"alembic": {map[string]string{
			"requirements.txt": "fastapi\nalembic\n", "alembic.ini": "", "main.py": "from fastapi import FastAPI\napp = FastAPI()\n",
		}, []string{"(alembic upgrade head)"}, nil},
		"celery beside flask": {map[string]string{
			"requirements.txt": "flask\ncelery\nredis\n", "app.py": flask + "celery = Celery(app.name)\n",
		}, []string{"app run :5000", "-worker[.] celery -A app.celery worker --loglevel=info :0 () redis"}, nil},
		"celery only talked to": {map[string]string{
			"requirements.txt": "flask\ncelery\n", "app.py": flask,
		}, []string{"app run :5000"}, []string{"worker"}},
		"a worker's config has a port it never opens": {map[string]string{
			"go.mod":              "module x.com/y\n\ngo 1.22\n",
			"cmd/api/main.go":     listen,
			"cmd/api/config.yml":  "http:\n  port: 5002\n",
			"cmd/work/main.go":    "package main\nfunc main() { select {} }\n",
			"cmd/work/config.yml": "http:\n  port: 5002\n",
		}, []string{"api[.] go run ./cmd/api :5002", "work[.] go run ./cmd/work :0"}, nil},
		"the README tells the port": {map[string]string{
			"go.mod": "module x.com/y\n\ngo 1.22\n", "cmd/shopd/main.go": "package main\nimport \"x.com/y/web\"\nfunc main() { web.Go() }\n", "web/w.go": "package web\nfunc Go() {}\n",
			"cmd/shop/main.go": "package main\nfunc main() {}\n",
			"README.md":        "Start `shopd` and open http://localhost:3100 in a browser.\n",
		}, []string{"./cmd/shopd :3100", "./cmd/shop :0"}, nil},
		"a database of its own": {map[string]string{
			"package.json": `{"name":"a","scripts":{"dev":"run-p db:* dev:next","db:server":"pglite-server --run 'x'","dev:next":"next dev","db:migrate":"drizzle-kit migrate"},"dependencies":{"next":"15","pg":"8"}}`,
			".env":         "DATABASE_URL=postgresql://postgres:postgres@127.0.0.1:5432/postgres\n",
		}, []string{"run dev :3000 () "}, []string{"postgres", "migrate"}},
		"a schema in another package": {map[string]string{
			"package.json":                           `{"name":"r","private":true,"workspaces":["apps/*","packages/*"],"scripts":{"prisma:deploy":"npm run deploy -w db"}}`,
			"package-lock.json":                      "{}",
			"apps/web/package.json":                  `{"name":"web","scripts":{"dev":"next dev"},"dependencies":{"next":"15","@r/db":"*"}}`,
			"apps/two/package.json":                  `{"name":"two","scripts":{"dev":"node a.js"},"dependencies":{"@r/db":"*"}}`,
			"packages/db/package.json":               `{"name":"@r/db","dependencies":{"@prisma/client":"6"}}`,
			"packages/db/schema.prisma":              "datasource db {\n provider = \"postgresql\"\n url = env(\"DATABASE_URL\")\n}\n",
			"packages/db/migrations/1/migration.sql": "",
		}, []string{"(npm --prefix ../.. run prisma:deploy)", " () postgres"}, nil},
		"settings beside backend and frontend": {map[string]string{
			"config.sample.yml":     "db:\n  host: localhost\n  port: 5432\n  user: wiki\n",
			"backend/package.json":  `{"name":"backend","scripts":{"dev":"node a.js"},"dependencies":{"pg":"8","express":"4"}}`,
			"backend/a.js":          "require('express')().listen(4000)\n",
			"frontend/package.json": `{"name":"frontend","scripts":{"dev":"vite"},"devDependencies":{"vite":"5"}}`,
		}, []string{":4000 () postgres", ":5173 ()  |"}, nil},
		"setup in the project's environment": {map[string]string{
			"Pipfile": "[packages]\nflask='*'\n", ".flaskenv": "FLASK_APP=blog\n", "blog/__init__.py": "from flask import Flask\napp = Flask(__name__)\n",
			"README.md": "## Run\n\n```\n$ pipenv install\n$ flask forge\n$ flask run\n```\n",
		}, []string{"(pipenv run flask forge)"}, nil},
		"babel.cfg is not C": {map[string]string{
			"Makefile": "run:\n\tpython x.py\n", "babel.cfg": "", "x.txt": "",
		}, nil, []string{"make run"}},
	} {
		got := brief(ScanProject(testkit.Setup(t, c.files))) + " |"
		for _, w := range c.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: no %q in\n  %s", name, w, got)
			}
		}
		for _, w := range c.not {
			if strings.Contains(got, w) {
				t.Errorf("%s: %q in\n  %s", name, w, got)
			}
		}
	}
}

// The reason names the database: a server is started, the database in it still has to exist.
func TestNeedNamesDatabase(t *testing.T) {
	pl := ScanProject(testkit.Setup(t, map[string]string{
		"pom.xml":              "<project><artifactId>a</artifactId><parent><artifactId>spring-boot-starter-parent</artifactId></parent><build><plugins><plugin><artifactId>spring-boot-maven-plugin</artifactId></plugin></plugins></build></project>",
		"src/main/java/A.java": "@SpringBootApplication\nclass A { public static void main(String[] a) {} }\n",
		"src/main/resources/application.properties": "spring.datasource.url=jdbc:mysql://localhost:3306/notes_app?useSSL=false\n",
	}))
	if len(pl.Parts) != 1 || !strings.Contains(pl.Parts[0].Why["needs"], "database notes_app") {
		t.Errorf("%s: %+v", brief(pl), pl.Parts)
	}
}
