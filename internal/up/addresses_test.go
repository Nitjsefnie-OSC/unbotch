package up

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pritam-ago/unbotch/internal/plan"
	"github.com/pritam-ago/unbotch/internal/testkit"
	"github.com/pritam-ago/unbotch/internal/testkit/upkit"
)

func TestServiceOfName(t *testing.T) {
	needs := []string{"mongodb", "redis"}
	for name, want := range map[string]string{"MONGO_URI": "mongodb", "MONGODB_URL": "mongodb", "MONGO_CONNECTION_STRING": "mongodb", "DATABASE_URL": "mongodb", "DB_URI": "mongodb", "DB": "mongodb", "REDIS_URL": "redis",
		"MONGO_USER": "", "DB_NAME": "", "DB_PASSWORD": "", "BASE_URL": "", "API_URL": "", "CLIENT_URL": "", "POSTGRES_URL": "", "DATABASE_HOST": "", "FRONTEND_URI": "", "TEST_DATABASE_URL": ""} {
		if got := serviceOfName(name, needs); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
	if got := serviceOfName("DATABASE_URL", []string{"mongodb", "postgres"}); got != "" {
		t.Errorf("two databases: which one can't be told, got %q", got)
	}
}

func TestNoAddress(t *testing.T) {
	for v, want := range map[string]bool{"": true, "XXXXXXXXXXXXX": true, "your_mongodb_uri": true, "<your connection string>": true, "mongodb+srv://<user>:<password>@cluster0.abcde.mongodb.net/x": true,
		"mongodb+srv://username:password@cluster0.mongodb.net/test": true, "postgresql://user:password@host:5432/db": true, "MongoDB connection string": true, "mongo_uri": true,
		"mongodb://localhost:27017/shop": false, "postgres://shop:hunter2@localhost:5432/shop": false, "postgresql://user:password@localhost:5432/mydb": false, "mongodb+srv://ann:s3cr3t@cluster0.k3j2h.mongodb.net/shop": false, "file:./dev.db": false, "sqlite:///app.db": false, "db.sqlite3": false, "localhost": false} {
		if got := noAddress(v); got != want {
			t.Errorf("%q: %v, want %v", v, got, want)
		}
	}
}

// A sample's placeholder gets the address of the database unbotch starts, when the answer is yes.
func TestFillAddresses(t *testing.T) {
	const sample = "PORT=5001\r\nexport MONGO_URL=\"XXXXXXXX\"\r\nBASE_URL=your_url\n"
	for answer, want := range map[string]string{"y\n": "PORT=5001\r\nexport MONGO_URL=mongodb://127.0.0.1:27017/my_shop\r\nBASE_URL=your_url\n", "n\n": sample} {
		root := filepath.Join(t.TempDir(), "My-Shop")
		os.MkdirAll(root, 0o755)
		env := filepath.Join(root, ".env")
		os.WriteFile(env, []byte(sample), 0o600)
		p := &plan.UpPart{Part: &plan.Part{Name: "api", Folder: ".", Needs: []string{"mongodb"}}, Kind: "node", Dir: root, Root: root}
		upkit.WithInput(t, answer)
		testkit.CaptureStderr(t, func() { fillAddresses(p, env, ".env") })
		if b, _ := os.ReadFile(env); string(b) != want {
			t.Errorf("answer %q:\n%q, want\n%q", answer, b, want)
		}
	}
}

// Without any sample, the code's own words say which settings it needs.
func TestGiveSettings(t *testing.T) {
	dir := testkit.Setup(t, map[string]string{
		"package.json":          "{}",
		"index.js":              "mongoose.connect(process.env.MONGO_URI)\nconst port = process.env.PORT || 3000\nconst r = process.env.REDIS_URL ?? 'redis://localhost'\njwt.sign(x, process.env.JWT_SECRET)\nstripe(process.env.STRIPE_KEY)\nsession(process.env.SESSION_SECRET)\n",
		".env":                  "SESSION_SECRET=abc\n",
		"client/package.json":   "{}",
		"client/a.js":           "process.env.COOKIE_SECRET",
		"node_modules/x/ind.js": "process.env.CSRF_SECRET",
	})
	p := &plan.UpPart{Part: &plan.Part{Name: "api", Folder: ".", Needs: []string{"mongodb", "redis"}}, Kind: "node", Dir: dir, Root: dir}
	out := testkit.CaptureStderr(t, func() { giveSettings(p) })
	env := strings.Join(p.Env, "\n")
	if len(p.Env) != 2 || !strings.Contains(env, "JWT_SECRET=unbotch-local-") || !strings.Contains(env, "MONGO_URI=mongodb://127.0.0.1:27017/") {
		t.Errorf("%s\n%s", env, out)
	}
	if !strings.Contains(out, "JWT_SECRET, MONGO_URI, and no file sets them") {
		t.Error(out)
	}
	py := testkit.Setup(t, map[string]string{"app.py": "import os\na = os.environ['DATABASE_URL']\nb = os.getenv('REDIS_URL', 'redis://x')\nc = os.getenv('FLASK_ENV')\n"})
	q := &plan.UpPart{Part: &plan.Part{Name: "api", Folder: ".", Needs: []string{"postgres", "redis"}}, Kind: "python", Dir: py, Root: py}
	testkit.CaptureStderr(t, func() { giveSettings(q) })
	if strings.Join(q.Env, " ") != "DATABASE_URL=postgresql://postgres:postgres@127.0.0.1:5432/postgres" {
		t.Error(q.Env)
	}
}
