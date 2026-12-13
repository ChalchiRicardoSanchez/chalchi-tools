package safecopy

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// nameKey compares validated UTF-8 paths. It never supplies a filesystem path
// or proves the driver's name equivalence rules. Each slash starts a new
// combining sequence. Unicode 17 expands the input to at most 3x its bytes.
func nameKey(s string, fold bool) string {
	if strings.IndexFunc(s, func(r rune) bool { return r >= utf8.RuneSelf }) < 0 {
		if fold {
			return strings.ToLower(s)
		}
		return s
	}

	nfd := make([]rune, 0, len(s))
	for _, r := range s {
		if r >= 0xac00 && r <= 0xd7a3 {
			// Hangul has 21 vowels and 28 trailing-consonant slots per vowel.
			i := r - 0xac00
			nfd = append(nfd, 0x1100+i/(21*28), 0x1161+i/28%21)
			if tail := i % 28; tail != 0 {
				nfd = append(nfd, 0x11a7+tail)
			}
		} else {
			nfd = appendMapped(nfd, r, nameDecomposition[r])
		}
	}
	orderMarks(nfd)
	if !fold {
		return string(nfd)
	}

	// Reorder before folding because a combining mark can become a starter
	// (e.g. U+0345). The fold table contains fully decomposed replacements.
	folded := make([]rune, 0, len(nfd))
	for _, r := range nfd {
		folded = appendMapped(folded, r, nameFold[r])
	}
	orderMarks(folded)
	return string(folded)
}

func appendMapped(dst []rune, r rune, replacement string) []rune {
	if replacement == "" {
		return append(dst, r)
	}
	for _, c := range replacement {
		dst = append(dst, c)
	}
	return dst
}

func orderMarks(rs []rune) {
	for i := 0; i < len(rs); {
		if nameCombiningClass[rs[i]] == 0 {
			i++
			continue
		}
		start := i
		for i < len(rs) && nameCombiningClass[rs[i]] != 0 {
			i++
		}
		if i-start > 1 {
			slices.SortStableFunc(rs[start:i], func(a, b rune) int {
				return int(nameCombiningClass[a]) - int(nameCombiningClass[b])
			})
		}
	}
}
