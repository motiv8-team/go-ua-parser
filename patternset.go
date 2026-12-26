package uax

// noPattern is returned by patternSet.match when nothing matched.
const noPattern = int32(1<<31 - 1)

// patternSet finds substrings from a fixed list in a single pass over the
// input, however long the list is (Aho-Corasick, compiled to a transition
// table). It is immutable after construction and never allocates while matching.
//
// Bytes that behave the same in every pattern share a class, which keeps the
// table small. A state is the offset of its row in table; the first cell of a
// row holds the lowest number of any pattern that ends in that state, the rest
// hold the next state for each class.
type patternSet struct {
	class [256]uint16
	table []int32
}

// newPatternSet compiles patterns. ids[i] is the number reported for
// patterns[i]. With fold, ASCII letters match regardless of case.
func newPatternSet(patterns []string, ids []int32, fold bool) *patternSet {
	ps := &patternSet{}
	for i := range ps.class {
		ps.class[i] = 1 // bytes that appear in no pattern
	}
	width := 2
	for _, p := range patterns {
		for i := 0; i < len(p); i++ {
			c := p[i]
			if fold {
				c = lowerASCII(c)
			}
			if ps.class[c] == 1 {
				ps.class[c] = uint16(width)
				width++
			}
		}
	}
	if fold {
		for c := 'A'; c <= 'Z'; c++ {
			ps.class[c] = ps.class[c+'a'-'A']
		}
	}

	addRow := func() int32 {
		s := int32(len(ps.table))
		ps.table = append(ps.table, make([]int32, width)...)
		ps.table[s] = noPattern
		return s
	}
	addRow() // root, state 0; a 0 transition means "not set yet" below
	for i, p := range patterns {
		s := int32(0)
		for j := 0; j < len(p); j++ {
			cell := s + int32(ps.class[p[j]])
			if ps.table[cell] == 0 {
				next := addRow()
				ps.table[cell] = next
			}
			s = ps.table[cell]
		}
		if ids[i] < ps.table[s] {
			ps.table[s] = ids[i]
		}
	}

	// Breadth-first, fill in the missing transitions from each state's longest
	// proper suffix, whose row is always complete by then.
	suffix := make([]int32, len(ps.table)/width)
	var queue []int32
	for c := 1; c < width; c++ {
		if s := ps.table[c]; s != 0 {
			queue = append(queue, s)
		}
	}
	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
		suf := suffix[int(s)/width]
		if ps.table[suf] < ps.table[s] {
			ps.table[s] = ps.table[suf]
		}
		for c := int32(1); c < int32(width); c++ {
			if next := ps.table[s+c]; next != 0 {
				suffix[int(next)/width] = ps.table[suf+c]
				queue = append(queue, next)
			} else {
				ps.table[s+c] = ps.table[suf+c]
			}
		}
	}
	return ps
}

// match returns the lowest number of any pattern contained in s, or noPattern.
func (ps *patternSet) match(s string) int32 {
	table := ps.table
	best := table[0]
	state := int32(0)
	for i := 0; i < len(s); i++ {
		state = table[state+int32(ps.class[s[i]])]
		if table[state] < best {
			best = table[state]
		}
	}
	return best
}

func lowerASCII(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		c += 'a' - 'A'
	}
	return c
}

// newWordSet compiles case-insensitive words, numbered by position.
func newWordSet(words ...string) *patternSet {
	ids := make([]int32, len(words))
	for i := range ids {
		ids[i] = int32(i)
	}
	return newPatternSet(words, ids, true)
}
