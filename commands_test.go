package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/pritam-ago/unbotch/internal/testkit"
)

// The commands that need no project: each must be in the help, and run from any folder.

func TestHelpListsCommands(t *testing.T) {
	out, code, _ := testkit.RunIn(t, t.TempDir(), "--help")
	for _, c := range []string{"unbotch doctor"} {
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
