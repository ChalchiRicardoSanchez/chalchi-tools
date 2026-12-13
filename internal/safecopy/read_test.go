package safecopy

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestReadValidation(t *testing.T) {
	for _, tc := range []struct {
		opts ReadOptions
		want error
	}{
		{ReadOptions{}, InvalidRequest},
		{ReadOptions{Mode: DryRun}, InvalidRequest},
		{ReadOptions{Mode: DryRun, Sources: []string{"source"}, ManifestIn: "manifest"}, InvalidRequest},
		{ReadOptions{Mode: VerifyOnly}, InvalidRequest},
		{ReadOptions{Mode: VerifyOnly, ManifestIn: "relative", Destination: "/destination"}, InvalidPath},
		{ReadOptions{Mode: DryRun, Sources: []string{"/source"}, Destination: "/"}, InvalidPath},
		{ReadOptions{Mode: DryRun, Sources: []string{"/source/../other"}, Destination: "/destination"}, InvalidPath},
		{ReadOptions{Mode: DryRun, Sources: make([]string, maxSourceRoots+1)}, LimitExceeded},
	} {
		r, err := Read(t.Context(), tc.opts)
		if err != tc.want || r.Complete || r.Verified || r.Publication.Strategy != "" || len(r.Items) != 0 {
			t.Errorf("rejected request returned %v, want %v and no results or strategy", err, tc.want)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Read(ctx, ReadOptions{}); err != context.Canceled {
		t.Fatalf("canceled read returned %v", err)
	}
}

func TestReadProjection(t *testing.T) {
	for _, path := range []string{"", "/a", "a/", "a//b", ".", "a/../b", "a/.", "a\x00b", "a\xff", `a\b`, "a:b", "a/.DS_Store", "a/._child/b"} {
		if err := validProjection(path); err != InvalidPath {
			t.Errorf("invalid projection %q returned %v", path, err)
		}
	}
	for _, path := range []string{"a/.hidden", "a/日本 😀", strings.Repeat("a", maxPathBytes), strings.Repeat("a/", maxComponents-1) + "b"} {
		if err := validProjection(path); err != nil {
			t.Fatalf("valid projection rejected with %v", err)
		}
	}
	for _, path := range []string{strings.Repeat("é", maxPathBytes/2+1), strings.Repeat("a/", maxComponents) + "b"} {
		if err := validProjection(path); err != LimitExceeded {
			t.Errorf("oversized projection returned %v", err)
		}
	}
}

func TestInventoryLimitsAndCollisions(t *testing.T) {
	for _, i := range []inventory{{roots: maxSourceRoots}, {used: inventoryBudget - 1}} {
		if err := i.add(Entry{Path: "a", Kind: DirectoryEntry}); err != LimitExceeded || len(i.items) != 0 {
			t.Fatal("accepted an entry beyond inventory limits")
		}
	}
	for _, fold := range []bool{false, true} {
		i := inventory{fold: fold}
		add := func(path string) error { return i.add(Entry{Path: path, Kind: DirectoryEntry}) }
		if add("Café") != nil || add("Café") != Collision || add("Cafe\u0301") != Collision {
			t.Fatal("duplicate or canonical collision missed")
		}
		if err := add("CAFÉ"); fold && err != Collision || !fold && err != nil {
			t.Errorf("case folding %t returned %v", fold, err)
		}
	}
}

func TestInventoryReference(t *testing.T) {
	const file = `{"type":"file","path":"Source/a","size":3,"sha256":"` + testDigest + `"}`
	const child = `{"type":"directory","path":"Source/a/b"}`
	const entries = file + "," + testDirectoryJSON
	doc := func(s string) *strings.Reader { return strings.NewReader(`{"version":1,"entries":[` + s + `]}`) }
	for _, invalid := range []string{
		"", file, strings.Replace(file, "Source/a", "Source", 1),
		child + "," + testDirectoryJSON, entries + "," + child,
		strings.Replace(entries, "Source/a", "source/a", 1),
	} {
		i := inventory{fold: true}
		if err := i.reference(t.Context(), doc(invalid), false); err != InvalidManifest {
			t.Errorf("invalid tree returned %v", err)
		}
	}
	i := inventory{fold: true}
	if err := i.reference(t.Context(), doc(entries), false); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		data string
		want error
	}{
		{testDirectoryJSON + "," + file, nil},
		{testDirectoryJSON, ReferenceMismatch},
		{entries + "," + child, ReferenceMismatch},
		{entries + "," + file, Collision},
		{strings.Replace(entries, "Source/a", "Source/A", 1), ReferenceMismatch},
		{strings.Replace(entries, `"size":3`, `"size":4`, 1), ReferenceMismatch},
		{strings.Replace(entries, testDigest, strings.Repeat("0", 64), 1), ReferenceMismatch},
	} {
		if err := i.reference(t.Context(), doc(tc.data), true); err != tc.want {
			t.Errorf("reference returned %v, want %v", err, tc.want)
		}
	}
	i.items[0].Status = Unstable
	if err := i.reference(t.Context(), doc(entries), true); err != ReferenceMismatch {
		t.Fatal("accepted an unstable source")
	}
	if items := i.ordered(); len(items) != 2 || items[0].Path != "Source" || items[1].Path != "Source/a" || items[1].Status != Unstable {
		t.Fatal("lost inventory order or status")
	}
}

func TestReadReportCompletion(t *testing.T) {
	for _, tc := range []struct {
		mode ReadMode
		last ReadStatus
		want error
	}{
		{DryRun, Identical, nil}, {DryRun, Missing, nil}, {DryRun, Conflict, nil},
		{VerifyOnly, Identical, nil}, {VerifyOnly, Missing, Mismatch}, {VerifyOnly, Conflict, Mismatch},
		{VerifyOnly, Pending, Incomplete}, {VerifyOnly, Unstable, Incomplete},
		{VerifyOnly, Unreadable, Incomplete}, {DryRun, UnsupportedEntry, Incomplete},
	} {
		r := ReadReport{Items: []ReadItem{{Status: Identical}, {Status: tc.last}}}
		if err := r.finish(tc.mode); err != tc.want || r.Complete != (tc.want != Incomplete) ||
			r.Verified != (tc.mode == VerifyOnly && tc.want == nil) || r.Items[0].Status != Identical {
			t.Errorf("%s ending in %s returned %v, complete=%t verified=%t", tc.mode, tc.last, err, r.Complete, r.Verified)
		}
	}
}

func TestReadJSONPrivacy(t *testing.T) {
	opts := ReadOptions{Sources: []string{"/private-source"}, Destination: "/private-destination", ManifestIn: "/private-reference"}
	report := ReadReport{Items: []ReadItem{{Entry: Entry{Path: "private-name", SHA256: [32]byte{42}}, Status: Missing}}}
	out, err := json.Marshal([]any{opts, report})
	if err != nil || strings.Contains(string(out), "private") || strings.Contains(string(out), "42") || !strings.Contains(string(out), "missing") {
		t.Fatal("JSON should expose comparison status without paths or digest")
	}
}
