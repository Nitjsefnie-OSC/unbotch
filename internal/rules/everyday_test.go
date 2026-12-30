package rules

import (
	"regexp"
	"strings"
	"testing"

	"github.com/pritam-ago/unbotch/internal/testkit"
)

// Real messages, and words the answer must have. lang is the command's, "" when it isn't known.
var everydayCases = []struct{ lang, out, want string }{
	{"", "To github.com:me/app.git\n ! [rejected]        main -> main (fetch first)\nerror: failed to push some refs to 'github.com:me/app.git'\nhint: Updates were rejected because the remote contains work that you do not\n", "commits that you don't have here"},
	{"", " ! [remote rejected] main -> main (protected branch hook declined)\nerror: failed to push some refs to 'https://github.com/me/app'\n", "protected branch hook declined"},
	{"", "error: src refspec main does not match any\nerror: failed to push some refs to 'origin'\n", "no branch called main"},
	{"", "fatal: refusing to merge unrelated histories\n", "--allow-unrelated-histories"},
	{"", "fatal: not a git repository (or any of the parent directories): .git\n", "isn't in a git repository"},
	{"", "Auto-merging src/app.js\nCONFLICT (content): Merge conflict in src/app.js\nAutomatic merge failed; fix conflicts and then commit the result.\n", "same lines src/app.js"},
	{"", "remote: error: File data/model.bin is 312.45 MB; this exceeds GitHub's file size limit of 100.00 MB\n", "data/model.bin"},
	{"", "fatal: detected dubious ownership in repository at '/workspace/app'\n", "safe.directory /workspace/app"},
	{"", "exec /app/server: exec format error\n", "another kind of processor"},
	{"", "ERROR: failed to solve: failed to compute cache key: failed to calculate checksum of ref 1a2b::3c: \"/requirements.txt\": not found\n", "copies /requirements.txt"},
	{"", "ERROR: failed to solve: process \"/bin/sh -c make build\" did not complete successfully: exit code: 2\n", "make build ended with 2"},
	{"", "service \"mongo\" is not running\n", "docker compose up -d mongo"},
	{"", "dependency failed to start: container app-db-1 is unhealthy\n", "docker logs app-db-1"},
	{"", "network proxy declared as external, but could not be found\n", "docker network create proxy"},
	{"", "The connection to the server localhost:8080 was refused - did you specify the right host or port?\n", "kubectl can't reach"},
	{"", "Error: Error acquiring the state lock\n\nLock Info:\n  ID:        1234\n", "force-unlock"},
	{"python", "botocore.exceptions.NoCredentialsError: Unable to locate credentials\n", "aws configure"},
	{"node", "ReplyError: NOAUTH Authentication required.\n    at parseError (/app/node_modules/redis-parser/lib/parser.js:179:12)\n", "Redis wants a password"},
	{"node", "Error: SASL: SCRAM-SERVER-FIRST-MESSAGE: client password must be a string\n    at Object.continueSession (/app/node_modules/pg/lib/crypto/sasl.js:36:11)\n", "gave PostgreSQL no password"},
	{"python", "psycopg2.errors.UniqueViolation: duplicate key value violates unique constraint \"users_email_key\"\nDETAIL:  Key (email)=(a@b.c) already exists.\n", "users_email_key allows it once"},
	{"python", "sqlite3.OperationalError: database is locked\n", "writing to the SQLite file"},
	{"node", "MongoServerError: Transaction numbers are only allowed on a replica set member or mongos\n", "--replSet"},
	{"java", "java.sql.SQLNonTransientConnectionException: Public Key Retrieval is not allowed\n", "allowPublicKeyRetrieval=true"},
	{"python", "torch.OutOfMemoryError: CUDA out of memory. Tried to allocate 2.00 GiB. GPU 0 has a total capacity of 7.79 GiB\n", "graphics card (GPU) ran out of memory"},
	{"python", "Traceback (most recent call last):\n  File \"/x/train.py\", line 3, in <module>\n    m.to('cuda')\nAssertionError: Torch not compiled with CUDA enabled\n", "without GPU support"},
	{"python", "RuntimeError: Expected all tensors to be on the same device, but found at least two devices, cuda:0 and cpu!\n", "part of the data is on cuda:0 and part on cpu,"},
	{"python", "RuntimeError: mat1 and mat2 shapes cannot be multiplied (32x512 and 256x10)\n", "32x512 doesn't fit 256x10"},
	{"python", "openai.RateLimitError: Error code: 429 - {'error': {'message': 'You exceeded your current quota, please check your plan and billing details.', 'type': 'insufficient_quota'}}\n", "quota is used up"},
	{"python", "anthropic.AuthenticationError: Error code: 401 - {'type': 'error', 'error': {'type': 'authentication_error', 'message': 'invalid x-api-key'}}\n", "doesn't accept the API key"},
	{"python", "anthropic.BadRequestError: Error code: 400 - {'error': {'message': 'prompt is too long: 215000 tokens > 200000 maximum'}}\n", "longer than the model can read"},
	{"python", "OSError: You are trying to access a gated repo.\nMake sure to have access to it at https://huggingface.co/meta-llama/Llama-3.1-8B.\nhuggingface_hub.errors.GatedRepoError: 401 Client Error.\n", "asked for access"},
	{"python", "A module that was compiled using NumPy 1.x cannot be run in\nNumPy 2.1.0 as it may crash. To support both 1.x and 2.x\nImportError: numpy.core.multiarray failed to import\n", "numpy<2"},
	{"python", "RuntimeError: Your system has an unsupported version of sqlite3. Chroma requires sqlite3 >= 3.35.0.\n", "Chroma needs SQLite"},
	{"python", "chromadb.errors.InvalidArgumentError: Collection expecting embedding with dimension of 384, got 1536\n", "384 and 1536"},
	{"python", "ImportError: libGL.so.1: cannot open shared object file: No such file or directory\n", "opencv-python-headless"},
	{"", "npm ERR! code EINTEGRITY\nnpm ERR! sha512-AAAA integrity checksum failed when using sha512\n", "lock file"},
	{"", " ERR_PNPM_WORKSPACE_PKG_NOT_FOUND  In apps/web: \"@repo/ui@workspace:*\" is in the dependencies but no package named \"@repo/ui\" is present in the workspace\n", "apps/web uses @repo/ui"},
	{"node", "Error: EBUSY: resource busy or locked, unlink 'C:\\app\\x.node'\n", "locked"},
	{"node", "Error: ENAMETOOLONG: name too long, open 'C:\\app\\x'\n", "too long"},
	{"node", "/app/a.js:2\nx = 2\n  ^\n\nTypeError: Assignment to constant variable.\n    at Object.<anonymous> (/app/a.js:2:3)\n\nNode.js v22.1.0\n", "declare it with let"},
	{"node", "SyntaxError: Unexpected token '<', \"<!DOCTYPE \"... is not valid JSON\n    at JSON.parse (<anonymous>)\n", "it was a web page"},
	{"node", "Error [ERR_HTTP_HEADERS_SENT]: Cannot set headers after they are sent to the client\n    at ServerResponse.setHeader (node:_http_outgoing:699:11)\n", "answered the same request twice"},
	{"node", "ReferenceError: window is not defined\n    at Object.<anonymous> (/app/a.js:1:1)\n", "window only exists in the browser"},
	{"node", "Error: Nest can't resolve dependencies of the UsersService (?). Please make sure that the argument UserRepository at index [0] is available in the UsersModule context.\n", "UsersService asks for"},
	{"python", "error: externally-managed-environment\n\n× This environment is externally managed\n", "python3 -m venv"},
	{"python", "sqlalchemy.exc.NoSuchModuleError: Can't load plugin: sqlalchemy.dialects:postgres\n", "postgresql://"},
	{"python", "pydantic.errors.PydanticImportError: `BaseSettings` has been moved to the `pydantic-settings` package.\n", "pip install pydantic-settings"},
	{"java", "no main manifest attribute, in target/app-plain.jar\n", "which class to start"},
	{"rust", "error: failed to run custom build command for `x v0.1.0`\n  Could not find `protoc`. If `protoc` is installed, try setting the `PROTOC` environment variable\n", "Protocol Buffers"},
	{"php", "production.ERROR: No application encryption key has been specified.\n", "key:generate"},
	{"node", "go: go.mod requires go >= 1.99 (running go 1.24.2; GOTOOLCHAIN=local)\n", "1.99"},
	// Python's own errors, in plain words
	{"python", "Traceback (most recent call last):\n  File \"/x/a.py\", line 2, in <module>\n    print(\"in 5 years: \" + 5)\nTypeError: can only concatenate str (not \"int\") to str\n", "input() always gives text"},
	{"python", "ValueError: invalid literal for int() with base 10: '12a'\n", "'12a', which isn't a whole number"},
	{"python", "NameError: name 'pritn' is not defined. Did you mean: 'print'?\n", "nothing is called pritn"},
	{"python", "TypeError: greet() missing 1 required positional argument: 'name'\n", "without something it needs: 'name'"},
	{"python", "AttributeError: 'list' object has no attribute 'push'\n", "type list has nothing called push"},
	{"python", "  File \"/x/a.py\", line 1\n    print((1)\n         ^\nSyntaxError: '(' was never closed\n", "close it there"},
	{"python", "KeyError: 'name'\n", "asked a dict for a key"},
}

func TestEveryday(t *testing.T) {
	for _, c := range everydayCases {
		testkit.Setup(t, nil)
		d := Diagnose(&Target{Lang: c.lang, Cmd: []string{"x"}}, &Result{Exit: 1, Out: c.out})
		all := strings.Join(append(append([]string{d.Cause}, d.Checks...), d.Advice...), "\n")
		if !strings.Contains(all, c.want) || d.Echo {
			t.Errorf("%.70q: want %q, got (echo %v):\n%s", c.out, c.want, d.Echo, all)
		}
		if regexp.MustCompile(`\$\{`).MatchString(all) {
			t.Errorf("%.70q: a group wasn't filled in: %s", c.out, all)
		}
	}
}

// An error nobody knows must be called unknown, however it's worded.
func TestRestatedIsUnknown(t *testing.T) {
	for _, c := range []struct{ lang, out string }{
		{"python", "Traceback (most recent call last):\n  File \"/x/a.py\", line 2, in <module>\nacme.errors.WidgetError: the widget is bent\n"},
		{"python", "TypeError: some message no rule knows\n"},
		{"node", "WidgetError: the widget is bent\n    at x (/app/a.js:1:1)\n"},
		{"java", "Exception in thread \"main\" com.acme.WidgetException: the widget is bent\n\tat com.acme.A.main(A.java:3)\n"},
		{"", "error: the widget is bent\n"},
	} {
		testkit.Setup(t, nil)
		if d := Diagnose(&Target{Lang: c.lang, Cmd: []string{"x"}}, &Result{Exit: 1, Out: c.out}); !d.Echo && !strings.HasPrefix(d.Cause, "I don't recognise") {
			t.Errorf("%q: called known: %s %q %q", c.out, d.Cause, d.Checks, d.Advice)
		}
	}
}

// Each pattern in the tables compiles: they're only compiled when needed.
func TestPatternsCompile(t *testing.T) {
	all := append(append([]says(nil), everyday...), plainWords...)
	for _, l := range langSays {
		all = append(all, l...)
	}
	for _, s := range all {
		s.re.Regexp()
	}
	for _, w := range pyWords {
		if w.re != nil {
			w.re.Regexp()
		}
	}
}
