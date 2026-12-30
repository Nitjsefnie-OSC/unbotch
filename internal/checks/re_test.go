package checks

import (
	"regexp"
	"regexp/syntax"
	"testing"
)

func TestNeeded(t *testing.T) {
	for _, c := range []struct {
		re   string
		want []string
	}{
		{`(?m)^error: linker (\S+) not found`, []string{"error: linker "}},
		{`(?i)EADDRINUSE|address already in use`, []string{"eaddrinuse", "address already in use"}},
		{`\d+|port`, nil},
		{`(?:port )?\d+`, nil},
		{`ab`, nil},
		{`(?:nope)*yes`, []string{"yes"}},
	} {
		p, err := syntax.Parse(c.re, syntax.Perl)
		if err != nil {
			t.Fatal(err)
		}
		got := needed(p)
		if len(got) != len(c.want) {
			t.Errorf("%s: %q, want %q", c.re, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%s: %q, want %q", c.re, got, c.want)
			}
		}
	}
}

func TestReIsTheSameAsRegexp(t *testing.T) {
	texts := []string{"", "Error: listen EADDRINUSE :::3000", "error: LISTEN eaddrinuse", "x\nport 80 in use\n", "ports 12", "\u0130 port"}
	for _, p := range []string{`(?i)eaddrinuse`, `EADDRINUSE`, `port (\d+)`, `(?m)^port \d+`, `(foo|port)s?`, `\d+`, `(?i)p(?:ort)+`} {
		want, got := regexp.MustCompile(p), Pat(p)
		for _, s := range texts {
			if want.MatchString(s) != got.MatchString(s) || want.FindString(s) != got.FindString(s) || want.ReplaceAllString(s, "<$0>") != got.ReplaceAllString(s, "<$0>") ||
				len(want.FindAllStringSubmatch(s, -1)) != len(got.FindAllStringSubmatch(s, -1)) {
				t.Errorf("%s differs on %q", p, s)
			}
		}
	}
}
