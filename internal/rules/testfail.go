package rules

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/pritam-ago/unbotch/internal/checks"
)

// Test runners say which tests failed among everything else they print. When no rule knows a
// deeper cause, that's the answer: the program ran, and a test disagrees with it.

// aRunner is how one test runner says how many failed, how many there were, and the first.
type aRunner struct {
	failed, total *regexp.Regexp // a number each
	passed        *regexp.Regexp // when it only says how many passed
	first         *regexp.Regexp // the groups together name the first failing test
	at            *regexp.Regexp // file and line of the failure
}

func rx(s string) *regexp.Regexp { return regexp.MustCompile(s) }

var testRunners = []aRunner{
	{failed: rx(`(?m)^\s*Tests\s+(\d+) failed`), total: rx(`(?m)^\s*Tests\s+\d+ failed.*\((\d+)\)`), first: rx(`(?m)^ FAIL  (\S+ > .+)$`), at: rx(`(?m)^ ❯ (?:.* )?([^\s()]+\.[cm]?[jt]sx?):(\d+):\d+$`)},
	{failed: rx(`(?m)^Tests:\s+(\d+) failed`), total: rx(`(?m)^Tests:.*?(\d+) total`), first: rx(`(?m)^  ● (.+)$`), at: rx(`(?m)^\s+at .*?\(?([^\s()]+\.(?:spec|test)\.[cm]?[jt]sx?):(\d+):\d+\)?$`)},
	{failed: rx(`(?m)^\s+(\d+) failing\b`), passed: rx(`(?m)^\s+(\d+) passing\b`), first: rx(`(?m)^  1\) ([^\n]+)\n\s+([^\n]+?):?\n`), at: rx(`(?m)^\s+at .*?\(?([^\s()]+\.[cm]?[jt]sx?):(\d+):\d+\)?$`)},
	{failed: rx(`(?m)^[#ℹ] fail ([1-9]\d*)`), total: rx(`(?m)^[#ℹ] tests (\d+)`), first: rx(`(?m)^(?:\s*not ok \d+ - |✖ )(.+?)(?: \([\d.]+ms\))?$`), at: rx(`(?m)location: '([^']+?):(\d+):\d+'|test at ([^\s:]+):(\d+)`)},
	{failed: rx(`(?m)^=+ .*?\b(\d+) failed\b.* in [\d.]+s`), passed: rx(`(?m)^=+ .*?\b(\d+) passed\b.* in [\d.]+s`), first: rx(`(?m)^FAILED (\S+::.+)$`), at: rx(`(?m)^([^\s:]+\.py):(\d+): \w+`)},
	{failed: rx(`(?m)^FAILED \((?:.*?)(?:failures|errors)=(\d+)`), total: rx(`(?m)^Ran (\d+) tests? in`), first: rx(`(?m)^(?:FAIL|ERROR): (.+)$`), at: rx(`File "([^"]+)", line (\d+), in test`)},
	{first: rx(`(?m)^\s*--- FAIL: (\S+)`), at: rx(`(?m)^\s+(\S+_test\.go):(\d+):`)},
}

var (
	noTestsJest   = rx(`(?m)^No tests found, exiting with code 1`)
	noTestsVitest = rx(`(?m)^No test files found, exiting with code 1`)
	noTestsPytest = rx(`collected 0 items\s+=+ no tests ran in`)
	pytestNoFile  = rx(`(?m)^ERROR: file or directory not found: (.+)$`)
	noFixture     = rx(`(?m)^E\s+fixture '(\w+)' not found`)
)

// fixtureFrom is the package that brings a pytest fixture.
var fixtureFrom = map[string]string{"db": "pytest-django", "client": "pytest-django or pytest-flask", "admin_client": "pytest-django", "django_user_model": "pytest-django",
	"settings": "pytest-django", "rf": "pytest-django", "mocker": "pytest-mock", "httpx_mock": "pytest-httpx", "requests_mock": "requests-mock", "benchmark": "pytest-benchmark",
	"page": "pytest-playwright", "anyio_backend": "anyio", "event_loop": "pytest-asyncio", "aiohttp_client": "pytest-aiohttp", "faker": "Faker", "snapshot": "syrupy", "respx_mock": "respx",
	"freezer": "pytest-freezer", "httpserver": "pytest-httpserver", "datadir": "pytest-datadir", "live_server": "pytest-django or pytest-flask", "postgresql": "pytest-postgresql"}

// testsFailed says which tests failed, or that none were found.
func testsFailed(t *Target, r *Result) *checks.Diagnosis {
	out := checks.Ansi.ReplaceAllString(r.Out, "")
	switch {
	case noTestsJest.MatchString(out), noTestsVitest.MatchString(out):
		tool, look := "jest", checks.Find(`(?m)^  testRegex:\s+(\S.*?) - \d+ match`, out)
		if look == nil {
			look = checks.Find(`(?m)^  testMatch:\s+(\S.*?) - \d+ match`, out)
		}
		if noTestsVitest.MatchString(out) {
			tool, look = "vitest", checks.Find(`(?m)^include: (.+)$`, out)
		}
		d := &checks.Diagnosis{Cause: tool + " found no test files, and it counts that as a failure"}
		if look != nil {
			d.Check("it looks for %s", look[1])
		}
		d.Advise("if the project has no tests yet, --passWithNoTests makes this pass")
		d.Advise("if it has, check the names of the test files against what it looks for")
		return d
	case pytestNoFile.MatchString(out):
		f := strings.TrimSpace(pytestNoFile.FindStringSubmatch(out)[1])
		d := &checks.Diagnosis{Cause: "there's no " + f + " here, so pytest had nothing to run"}
		if n := checks.Closest(filepath.Base(f), checks.FileNames(filepath.Dir(f))); n != "" {
			d.Check("the closest name there is %s", n)
		}
		d.Advise("check the path, and that you're in the project's folder")
		return d
	case noTestsPytest.MatchString(out):
		d := &checks.Diagnosis{Cause: "pytest found no tests here"}
		d.Advise("it runs functions called test_... in files called test_*.py or *_test.py")
		return d
	case noFixture.MatchString(out):
		name := noFixture.FindStringSubmatch(out)[1]
		d := &checks.Diagnosis{Cause: fmt.Sprintf("a test asks for the pytest fixture %s, and nothing here defines it", name)}
		if p := fixtureFrom[name]; p != "" {
			d.Advise("%s is a fixture that %s brings: install the project's test packages", name, p)
		} else {
			d.Advise("define it in the test file or in a conftest.py beside it or above it, or install the pytest plugin that brings it")
		}
		return d
	}
	for _, k := range testRunners {
		first := k.first.FindStringSubmatch(out)
		if first == nil {
			continue
		}
		n, total := 0, 0
		if k.failed == nil {
			n = len(k.first.FindAllString(out, -1))
		} else if m := k.failed.FindStringSubmatch(out); m != nil {
			n, _ = strconv.Atoi(m[1])
		}
		if n == 0 {
			continue
		}
		if k.total != nil {
			if m := k.total.FindStringSubmatch(out); m != nil {
				total, _ = strconv.Atoi(m[1])
			}
		} else if k.failed != nil {
			total = n
			if m := k.passed.FindStringSubmatch(out); m != nil {
				p, _ := strconv.Atoi(m[1])
				total += p
			}
		}
		many := fmt.Sprintf("%d of %d tests failed", n, total)
		if total < n {
			many = fmt.Sprintf("%d tests failed", n)
			if n == 1 {
				many = "1 test failed"
			}
		}
		name := strings.TrimSpace(strings.Join(first[1:], " "))
		if n > 1 {
			many += ", the first"
		}
		d := &checks.Diagnosis{Cause: many + ": " + name}
		if m := k.at.FindStringSubmatch(out); m != nil {
			f, l := m[1], m[2]
			if f == "" && len(m) > 4 {
				f, l = m[3], m[4]
			}
			if checks.UserFile(f) {
				d.File = f
				d.Line, _ = strconv.Atoi(l)
			}
		}
		d.Advise("the program itself ran: this test expects something else from it. Its own message above says what it got")
		return d
	}
	return nil
}
