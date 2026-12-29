package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pritam-ago/unbotch/internal/testkit"
)

// The commands that need no project: each must be in the help, and run from any folder.

func TestHelpListsCommands(t *testing.T) {
	out, code, _ := testkit.RunIn(t, t.TempDir(), "--help")
	for _, c := range []string{"unbotch doctor", "unbotch explain"} {
		if code != 0 || !strings.Contains(out, c) {
			t.Errorf("--help (exit %d) doesn't list %q:\n%s", code, c, out)
		}
	}
}

func TestDoctorCommand(t *testing.T) {
	dir := t.TempDir()
	out, code, _ := testkit.RunIn(t, dir, "doctor")
	if code != 0 && code != 1 || !strings.Contains(out, "unbotch doctor") || !strings.Contains(out, "Ports") {
		t.Fatalf("doctor exited %d:\n%s", code, out)
	}
	out, code, _ = testkit.RunIn(t, dir, "doctor", "--json")
	var r struct {
		Items    []map[string]any `json:"items"`
		Problems int              `json:"problems"`
	}
	if err := json.Unmarshal([]byte(out), &r); err != nil || len(r.Items) == 0 {
		t.Fatalf("doctor --json (exit %d) isn't JSON: %v\n%s", code, err, out)
	}
	if (r.Problems > 0) != (code == 1) {
		t.Errorf("doctor --json exited %d with %d problems", code, r.Problems)
	}
	if _, code, _ = testkit.RunIn(t, dir, "doctor", "--nope"); code != 2 {
		t.Errorf("an unknown doctor option exited %d, not 2", code)
	}
}

func TestExplainCommand(t *testing.T) {
	dir := t.TempDir()
	const npmErr = "npm ERR! Missing script: \"start\"\nnpm ERR!\nnpm ERR! To see a list of scripts, run:\nnpm ERR!   npm run\n"
	out, code, _ := testkit.RunIn(t, dir, "explain", npmErr)
	if code != 0 || !strings.Contains(out, "What it means:") || !strings.Contains(out, "errors/npm-err-missing-script-start/") {
		t.Errorf("explain with the text as an argument exited %d:\n%s", code, out)
	}
	log := filepath.Join(dir, "build.log")
	os.WriteFile(log, []byte("> app@1.0.0 dev\n> vite\n\nerror when starting dev server:\nError: Port 5173 is already in use\n"), 0o644)
	if out, code, _ = testkit.RunIn(t, dir, "explain", log); code != 0 || !strings.Contains(out, "5173") {
		t.Errorf("explain build.log exited %d:\n%s", code, out)
	}
	c := exec.Command(testkit.Bin(), "explain")
	c.Dir, c.Stdin = dir, strings.NewReader("Error: listen EADDRINUSE: address already in use :::3000\n")
	b, _ := c.CombinedOutput()
	if c.ProcessState.ExitCode() != 0 || !strings.Contains(string(b), "errors/eaddrinuse-address-already-in-use/") {
		t.Errorf("piped into explain, it exited %d:\n%s", c.ProcessState.ExitCode(), b)
	}
	if out, code, _ = testkit.RunIn(t, dir, "explain", "the flux capacitor is out of sync"); code != 1 || !strings.Contains(out, "I don't recognise") {
		t.Errorf("an unknown error exited %d:\n%s", code, out)
	}
	c = exec.Command(testkit.Bin(), "explain")
	c.Dir, c.Stdin = dir, strings.NewReader("  \n")
	c.Run()
	if c.ProcessState.ExitCode() != 2 {
		t.Errorf("no text exited %d, not 2", c.ProcessState.ExitCode())
	}
}
