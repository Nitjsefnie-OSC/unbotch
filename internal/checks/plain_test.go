package checks

import (
	"strings"
	"testing"
)

// One plain line for the word an answer leans on; none for an answer with no such word.
func TestPlain(t *testing.T) {
	for _, c := range []struct {
		d    Diagnosis
		want string
	}{
		{Diagnosis{Cause: "port 3000 is already in use"}, "a port is the number"},
		{Diagnosis{Cause: "vite isn't installed: the dev script runs it", Checks: []string{"package.json lists it, but there's no node_modules folder"}}, "node_modules is the folder"},
		{Diagnosis{Cause: "package-lock.json doesn't match package.json, and npm ci won't change it"}, "the lockfile"},
		{Diagnosis{Cause: `Python can't find the module "flask"`, Checks: []string{"it's installed in .venv/bin/python, but you ran a different Python"}}, "a virtual environment"},
		{Diagnosis{Cause: "the environment variable WEATHER_API_KEY isn't set"}, "an environment variable is a setting"},
		{Diagnosis{Cause: "IndexError: list index out of range"}, ""},
		{Diagnosis{Cause: "port 3000 is free, I just opened and closed it", Ok: true}, ""},
	} {
		if got := Plain(&c.d); c.want == "" && got != "" || !strings.HasPrefix(got, c.want) {
			t.Errorf("%q: got %q, want %q", c.d.Cause, got, c.want)
		}
	}
}
