package uax

import (
	"math/rand"
	"regexp"
	"strings"
	"testing"
)

// randomString uses a tiny alphabet so that patterns overlap a lot.
func randomString(r *rand.Rand, max int) string {
	b := make([]byte, r.Intn(max+1))
	for i := range b {
		b[i] = "abAB/\xff"[r.Intn(6)]
	}
	return string(b)
}

func TestPatternSetMatchesNaiveSearch(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for round := 0; round < 2000; round++ {
		fold := round%2 == 0
		patterns := make([]string, 1+r.Intn(8))
		ids := make([]int32, len(patterns))
		for i := range patterns {
			patterns[i] = randomString(r, 5)
			ids[i] = int32(i * 3)
		}
		ps := newPatternSet(patterns, ids, fold)
		for n := 0; n < 20; n++ {
			s := randomString(r, 20)
			want := noPattern
			for i, p := range patterns {
				if strings.Contains(s, p) || fold && containsFold(s, p) {
					want = ids[i]
					break
				}
			}
			if got := ps.match(s); got != want {
				t.Fatalf("match(%q) with %q, fold=%v: got %d, want %d", s, patterns, fold, got, want)
			}
		}
	}
}

func TestPatternSetAllBytes(t *testing.T) {
	var all [256]byte
	for i := range all {
		all[i] = byte(i)
	}
	ps := newPatternSet([]string{string(all[:])}, []int32{4}, false)
	if got := ps.match("x" + string(all[:]) + "x"); got != 4 {
		t.Errorf("got %d, want 4", got)
	}
	if got := ps.match(string(all[1:])); got != noPattern {
		t.Errorf("got %d, want no match", got)
	}
}

// TestLookupOrder checks lookup against a plain scan of the rule list: the first
// matching exact rule, otherwise the first matching rule of any other kind.
func TestLookupOrder(t *testing.T) {
	r := rand.New(rand.NewSource(2))
	for round := 0; round < 2000; round++ {
		rt := ruleTable{rules: make([]rule, r.Intn(10))}
		for i := range rt.rules {
			ru := &rt.rules[i]
			ru.pattern = randomString(r, 3)
			ru.matchType = matchType(r.Intn(4))
			if ru.matchType == matchExact && ru.pattern == "" {
				ru.pattern = "a"
			}
			if ru.matchType == matchRegex {
				ru.re = regexp.MustCompile(regexp.QuoteMeta(strings.ToValidUTF8(ru.pattern, "")) + "$")
			}
		}
		rt.buildIndex()
		for n := 0; n < 20; n++ {
			s := randomString(r, 6)
			var want *rule
			for _, exact := range []bool{true, false} {
				for i := range rt.rules {
					if want == nil && (rt.rules[i].matchType == matchExact) == exact && rt.rules[i].matches(s) {
						want = &rt.rules[i]
					}
				}
			}
			if got, ok := rt.lookup(s); got != want || ok != (want != nil) {
				t.Fatalf("lookup(%q) in %+v: got %+v, want %+v", s, rt.rules, got, want)
			}
		}
	}
}

func TestLookupLongExactPattern(t *testing.T) {
	long := strings.Repeat("x", 80)
	rt := ruleTable{rules: []rule{{pattern: long}, {pattern: long[:63]}}}
	rt.buildIndex()
	for n, want := range map[int]bool{62: false, 63: true, 64: false, 80: true} {
		if _, ok := rt.lookup(long[:n]); ok != want {
			t.Errorf("length %d: got %v, want %v", n, ok, want)
		}
	}
}

func TestParseDoesNotAllocate(t *testing.T) {
	p, _ := NewParser()
	var out Result
	for _, name := range []string{"ChromeDesktop", "EdgeDesktop", "FirefoxDesktop", "AndroidChrome", "Googlebot", "GPTBot", "Curl"} {
		in := Input{UAString: benchUAs[name]}
		if n := testing.AllocsPerRun(100, func() { p.ParseInto(in, &out) }); n != 0 {
			t.Errorf("%s: %v allocations, want 0", name, n)
		}
	}
	// iOS writes its version as 17_4; turning that into 17.4 takes one.
	in := Input{UAString: benchUAs["SafariMobile"]}
	if n := testing.AllocsPerRun(100, func() { p.ParseInto(in, &out) }); n > 1 {
		t.Errorf("SafariMobile: %v allocations, want at most 1", n)
	}
}

func BenchmarkRuleLookup(b *testing.B) {
	p, _ := NewParser()
	names := []string{"Mozilla", "AppleWebKit", "Chrome", "Safari", "Googlebot", "SamsungBrowser"}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p.bots.lookup(names[i%len(names)])
	}
}
