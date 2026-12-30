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
		"a library that rebuilds itself through another script": {map[string]string{
			"package.json": `{"name":"a","main":"dist/i.js","scripts":{"build":"tsup src","dev":"pnpm build --watch"},"devDependencies":{"vite":"5"}}`,
		}, nil, []string{"run dev"}},
		"a watching script beside a server": {map[string]string{
			"package.json": `{"name":"a","scripts":{"dev":"tsc -w & node a.js"}}`,
		}, []string{"run dev"}, nil},
		"a page in front of nginx": {map[string]string{
			"docker-compose.yml": "services:\n  web:\n    build: ./web\n    ports: ['8080:80']\n", "web/package.json": `{"name":"web","scripts":{"dev":"vite"},"devDependencies":{"vite":"5"}}`,
			"api/package.json": `{"name":"api","scripts":{"dev":"node a.js"}}`,
		}, []string{"web[web] npm run dev :5173"}, nil},
		"a README's folder tree": {map[string]string{
			"go.mod": "module x.com/y\n\ngo 1.22\n", "main.go": listen, "README.md": "```\ncmd/        programs\nmigrations/   SQL migrations per driver\n```\n",
		}, []string{"go run . :0 ()"}, nil},
		"magefiles": {map[string]string{
			"go.mod": "module x.com/y\n\ngo 1.22\n", "magefiles/m.go": "//go:build mage\n\npackage main\n\nfunc Build() {}\n", "y.go": "package y\n",
		}, nil, []string{"go run"}},
		"modules that import their neighbours": {map[string]string{
			"requirements.txt": "fastapi\n", "src/main.py": "import store\nfrom fastapi import FastAPI\napp = FastAPI()\n", "src/store.py": "",
		}, []string{"uvicorn main:app --reload --app-dir src :8000"}, nil},
		"modules of a package": {map[string]string{
			"requirements.txt": "fastapi\n", "src/main.py": "from src import store\nfrom fastapi import FastAPI\napp = FastAPI()\n", "src/store.py": "",
		}, []string{"uvicorn src.main:app --reload :8000"}, nil},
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

// An app that uses a workspace library as built files needs them built first, in a fresh clone.
func TestWorkspaceLibrariesAreBuilt(t *testing.T) {
	files := map[string]string{
		"package.json":             `{"name":"r","private":true,"workspaces":["apps/*","libs/*"]}`,
		"apps/web/package.json":    `{"name":"web","scripts":{"dev":"vite"},"dependencies":{"@r/ui":"*","@r/src":"*"},"devDependencies":{"vite":"5"}}`,
		"libs/ui/package.json":     `{"name":"@r/ui","scripts":{"build":"tsup"},"exports":{".":{"types":"./dist/i.d.ts","import":"./dist/i.js"}},"dependencies":{"@r/core":"*"}}`,
		"libs/core/package.json":   `{"name":"@r/core","scripts":{"build":"tsup"},"main":"dist/i.js"}`,
		"libs/src/package.json":    `{"name":"@r/src","scripts":{"build":"tsup"},"main":"./src/index.ts"}`,
		"libs/src/src/index.ts":    "",
		"libs/unused/package.json": `{"name":"@r/unused","scripts":{"build":"tsup"},"main":"dist/i.js"}`,
	}
	want := "npm --prefix ../../libs/core run build && npm --prefix ../../libs/ui run build"
	if pl := ScanProject(testkit.Setup(t, files)); len(pl.Parts) != 1 || pl.Parts[0].Build != want {
		t.Errorf("npm: %+v", pl.Parts[0])
	}
	files["pnpm-workspace.yaml"], files["pnpm-lock.yaml"] = "packages:\n  - apps/*\n  - libs/*\n", ""
	if pl := ScanProject(testkit.Setup(t, files)); len(pl.Parts) != 1 || pl.Parts[0].Build != `pnpm --filter "web^..." run build` {
		t.Errorf("pnpm: %+v", pl.Parts[0])
	}
	files["libs/ui/dist/i.js"], files["libs/core/dist/i.js"] = "", ""
	if pl := ScanProject(testkit.Setup(t, files)); pl.Parts[0].Build != "" {
		t.Errorf("already built: %+v", pl.Parts[0])
	}
}

// Tauri starts the page's server itself, with the command its settings name.
func TestTauriStartsThePage(t *testing.T) {
	pl := ScanProject(testkit.Setup(t, map[string]string{
		"package.json":              `{"name":"a","scripts":{"dev":"tauri dev"},"devDependencies":{"@tauri-apps/cli":"2"}}`,
		"src-tauri/tauri.conf.json": `{"build":{"beforeDevCommand":"npm --prefix ui run dev","devUrl":"http://localhost:3000"}}`,
		"src-tauri/Cargo.toml":      "[package]\nname='a'\n", "src-tauri/src/main.rs": "fn main() {}\n",
		"ui/package.json": `{"name":"ui","scripts":{"dev":"next dev"},"dependencies":{"next":"15"}}`,
	}))
	if len(pl.Parts) != 1 || !strings.Contains(pl.Parts[0].Install, "--prefix ui") {
		t.Errorf("%s: %+v", brief(pl), pl.Parts[0])
	}
}
