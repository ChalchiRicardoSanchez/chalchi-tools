package safecopy

import (
	"strings"
	"testing"
)

func TestNameKey(t *testing.T) {
	for _, tc := range []struct{ path, sensitive, folded string }{
		{"ABC/File-001", "ABC/File-001", "abc/file-001"},
		{"Å/Å", "A\u030a/A\u030a", "a\u030a/a\u030a"},
		{"ACCIÓN/ᾲ", "ACCIO\u0301N/α\u0300\u0345", "accio\u0301n/α\u0300ι"},
		{"Σςσ/ß/İı", "Σςσ/ß/I\u0307ı", "σσσ/ss/i\u0307ı"},
		{"Ꭰꭰ", "Ꭰꭰ", "ᎠᎠ"},
		{"①Ａ/ﬃ", "①Ａ/ﬃ", "①ａ/ffi"},                 // Fold a ligature without applying NFKD.
		{"\U00016ea0", "\U00016ea0", "\U00016ebb"}, // Unicode 17 Beria Erfe
		{"\U0001d15e", "\U0001d157\U0001d165", "\U0001d157\U0001d165"},
		{"A\u0345\u0316/\u0301\u0327", "A\u0316\u0345/\u0327\u0301", "a\u0316ι/\u0327\u0301"},
		{"B\u0301\u0300", "B\u0301\u0300", "b\u0301\u0300"}, // Equal classes keep order.
	} {
		for _, fold := range []bool{false, true} {
			want := tc.sensitive
			if fold {
				want = tc.folded
			}
			if got := nameKey(tc.path, fold); got != want || nameKey(got, fold) != got {
				t.Errorf("nameKey(%+q, %t) = %+q, want stable %+q", tc.path, fold, got, want)
			}
		}
	}
}

func TestNameKeyHangul(t *testing.T) {
	const jamo = "\u1100\u1161\u1100\u1161\u11a8\u1112\u1175\u11c2"
	for _, fold := range []bool{false, true} {
		if nameKey("가각힣", fold) != jamo || nameKey(jamo, fold) != jamo {
			t.Fatal("Hangul syllables and decomposed jamo differ")
		}
	}
}

func TestNameKeyBounds(t *testing.T) {
	// Long nonstarter runs must keep every mark without inserting separators.
	in := strings.Repeat("\u0301\u0327", 1024)
	want := strings.Repeat("\u0327", 1024) + strings.Repeat("\u0301", 1024)
	if nameKey(in, true) != want {
		t.Fatal("lost or misordered combining marks")
	}
	for _, fold := range []bool{false, true} {
		long := strings.Repeat("힣", 1365)
		if len(nameKey(long, fold)) != 3*len(long) {
			t.Fatal("unexpected maximum byte expansion")
		}
	}
}
