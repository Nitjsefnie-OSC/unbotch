package checks

import (
	"regexp"
	"regexp/syntax"
	"strings"
	"sync"
)

// Re is a pattern that costs almost nothing until it might match. The rules hold hundreds of them,
// and an error matches one or two: so each is compiled when it's first needed, and looks for a word
// it can't do without before it reads the whole output.
type Re struct {
	src  string
	once sync.Once
	need []string // one of these is in every match, in lower case; nil when there's no such word
	comp sync.Once
	re   *regexp.Regexp
}

// Rx makes one from a pattern written in the code. A mistake in it is found by TestPatternsCompile
// or at the first use, not at the start.
func Rx(pattern string) *Re { return &Re{src: pattern} }

var kept sync.Map // pattern to *Re

// Pat is Rx for a pattern written where it's used: the same pattern is made once.
func Pat(pattern string) *Re {
	if r, ok := kept.Load(pattern); ok {
		return r.(*Re)
	}
	r, _ := kept.LoadOrStore(pattern, Rx(pattern))
	return r.(*Re)
}

func (r *Re) String() string { return r.src }

// Regexp is the compiled pattern.
func (r *Re) Regexp() *regexp.Regexp {
	r.comp.Do(func() { r.re = regexp.MustCompile(r.src) })
	return r.re
}

// May says whether s could match: false is certain.
func (r *Re) May(s string) bool {
	r.once.Do(func() {
		if p, err := syntax.Parse(r.src, syntax.Perl); err == nil {
			r.need = needed(p)
		}
	})
	if r.need == nil {
		return true
	}
	low := lower(s)
	for _, w := range r.need {
		if strings.Contains(low, w) {
			return true
		}
	}
	return false
}

func (r *Re) MatchString(s string) bool { return r.May(s) && r.Regexp().MatchString(s) }

func (r *Re) FindString(s string) string {
	if !r.May(s) {
		return ""
	}
	return r.Regexp().FindString(s)
}

func (r *Re) FindStringIndex(s string) []int {
	if !r.May(s) {
		return nil
	}
	return r.Regexp().FindStringIndex(s)
}

func (r *Re) FindStringSubmatch(s string) []string {
	if !r.May(s) {
		return nil
	}
	return r.Regexp().FindStringSubmatch(s)
}

func (r *Re) FindStringSubmatchIndex(s string) []int {
	if !r.May(s) {
		return nil
	}
	return r.Regexp().FindStringSubmatchIndex(s)
}

func (r *Re) FindAllString(s string, n int) []string {
	if !r.May(s) {
		return nil
	}
	return r.Regexp().FindAllString(s, n)
}

func (r *Re) FindAllStringSubmatch(s string, n int) [][]string {
	if !r.May(s) {
		return nil
	}
	return r.Regexp().FindAllStringSubmatch(s, n)
}

func (r *Re) ReplaceAllString(s, with string) string {
	if !r.May(s) {
		return s
	}
	return r.Regexp().ReplaceAllString(s, with)
}

func (r *Re) FindAllStringIndex(s string, n int) [][]int {
	if !r.May(s) {
		return nil
	}
	return r.Regexp().FindAllStringIndex(s, n)
}

func (r *Re) ReplaceAllStringFunc(s string, f func(string) string) string {
	if !r.May(s) {
		return s
	}
	return r.Regexp().ReplaceAllStringFunc(s, f)
}

// lower is strings.ToLower, remembering the last few long answers: hundreds of patterns are asked
// about the same output, one after the other.
func lower(s string) string {
	if len(s) < 64 {
		return strings.ToLower(s)
	}
	lowMu.Lock()
	defer lowMu.Unlock()
	for _, l := range lows {
		if len(l[0]) == len(s) && l[0] == s { // the same string in memory is equal at once
			return l[1]
		}
	}
	low := strings.ToLower(s)
	lows[lowNext] = [2]string{s, low}
	lowNext = (lowNext + 1) % len(lows)
	return low
}

var (
	lowMu   sync.Mutex
	lows    [4][2]string
	lowNext int
)

// needed are words of which every match of p has at least one, in lower case: the longest ones p
// offers. It's nil when p has no word of 3 letters or more that a match can't do without.
func needed(p *syntax.Regexp) []string {
	switch p.Op {
	case syntax.OpLiteral:
		w := strings.ToLower(string(p.Rune))
		// Without case, k also matches the Kelvin sign and s the long s: nobody prints those.
		if len(w) < 3 {
			return nil
		}
		return []string{w}
	case syntax.OpCapture, syntax.OpPlus:
		return needed(p.Sub[0])
	case syntax.OpRepeat:
		if p.Min > 0 {
			return needed(p.Sub[0])
		}
	case syntax.OpConcat:
		var best []string
		for _, s := range p.Sub {
			if n := needed(s); n != nil && (best == nil || shortest(n) > shortest(best)) {
				best = n
			}
		}
		return best
	case syntax.OpAlternate:
		var all []string
		for _, s := range p.Sub {
			n := needed(s)
			if n == nil {
				return nil
			}
			all = append(all, n...)
		}
		if len(all) > 24 {
			return nil
		}
		return all
	}
	return nil
}

func shortest(words []string) int {
	n := len(words[0])
	for _, w := range words {
		n = min(n, len(w))
	}
	return n
}
