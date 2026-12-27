package uax

import (
	"regexp"
	"strings"
)

type matchType int

const (
	matchExact matchType = iota
	matchContains
	matchPrefix
	matchRegex
)

type rule struct {
	pattern   string
	matchType matchType
	re        *regexp.Regexp

	browserName    string
	browserFamily  string
	browserChannel string
	engineName     string
	osName         string
	deviceType     string
	deviceVendor   string
	deviceModel    string
	cpuArch        string
	cpuBits        int
	appName        string
	appKind        string
	botName        string
	botClass       BotClass
	botVendor      string
	botIsVerified  bool

	versionFrom int
}

func (r *rule) matches(candidate string) bool {
	switch r.matchType {
	case matchExact:
		return candidate == r.pattern
	case matchContains:
		return strings.Contains(candidate, r.pattern)
	case matchPrefix:
		return strings.HasPrefix(candidate, r.pattern)
	case matchRegex:
		if r.re != nil {
			return r.re.MatchString(candidate)
		}
		return false
	}
	return false
}

// ruleTable holds an ordered rule list and the indexes used to search it.
// An exact rule always beats a non-exact one; otherwise the first rule wins.
type ruleTable struct {
	rules []rule

	// exact maps a token to its first exact rule. exactLens is a filter in
	// front of it: bit n of exactLens[c] is set if some exact pattern starts
	// with byte c and is n bytes long (bit 63: 63 or longer).
	exact     map[string]int32
	exactLens [256]uint64

	contains *patternSet // all contains rules
	others   []int32     // prefix and regex rules, in order
}

func (rt *ruleTable) buildIndex() {
	rt.exact = make(map[string]int32, len(rt.rules))
	rt.exactLens = [256]uint64{}
	rt.contains = nil
	rt.others = nil

	var patterns []string
	var ids []int32
	for i := range rt.rules {
		r := &rt.rules[i]
		switch r.matchType {
		case matchExact:
			if r.pattern == "" {
				continue // tokens are never empty
			}
			if _, dup := rt.exact[r.pattern]; !dup {
				rt.exact[r.pattern] = int32(i)
				rt.exactLens[r.pattern[0]] |= lenBit(r.pattern)
			}
		case matchContains:
			patterns = append(patterns, r.pattern)
			ids = append(ids, int32(i))
		default:
			rt.others = append(rt.others, int32(i))
		}
	}
	if len(patterns) > 0 {
		rt.contains = newPatternSet(patterns, ids, false)
	}
}

func lenBit(s string) uint64 {
	if len(s) >= 63 {
		return 1 << 63
	}
	return 1 << uint(len(s))
}

func (rt *ruleTable) lookup(candidate string) (*rule, bool) {
	if candidate != "" && rt.exactLens[candidate[0]]&lenBit(candidate) != 0 {
		if i, ok := rt.exact[candidate]; ok {
			return &rt.rules[i], true
		}
	}
	return rt.lookupNonExact(candidate)
}

// lookupNonExact returns the first contains, prefix or regex rule that matches.
func (rt *ruleTable) lookupNonExact(candidate string) (*rule, bool) {
	best := noPattern
	if rt.contains != nil {
		best = rt.contains.match(candidate)
	}
	for _, i := range rt.others {
		if i > best {
			break
		}
		if rt.rules[i].matches(candidate) {
			best = i
			break
		}
	}
	if best == noPattern {
		return nil, false
	}
	return &rt.rules[best], true
}
