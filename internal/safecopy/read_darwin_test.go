//go:build darwin && cgo

package safecopy

import (
	"bytes"
	"crypto/sha256"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func newReadFixture(t *testing.T) string {
	t.Helper()
	base := fixture(t)
	must(t, os.Mkdir(base+"/home", 0700))
	t.Setenv("HOME", base+"/home")
	t.Setenv("XDG_CONFIG_HOME", base+"/home")
	t.Setenv("TMPDIR", base+"/home")
	must(t, os.Mkdir(base+"/dest", 0700))
	return base
}

type readFixtureEntry struct {
	FileIdentity
	digest [32]byte
}

// Observe the full fixture, including HOME, ignored files and root directories.
// Exclude access times. Never follow a symlink or read a special file.
func readFixtureState(t *testing.T, base string) map[string]readFixtureEntry {
	t.Helper()
	state := make(map[string]readFixtureEntry)
	must(t, filepath.WalkDir(base, func(path string, _ os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		var st unix.Stat_t
		if err := unix.Lstat(path, &st); err != nil {
			return err
		}
		entry := readFixtureEntry{FileIdentity: identity(&st)}
		if st.Mode&unix.S_IFMT == unix.S_IFREG {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			entry.digest = sha256.Sum256(data)
		}
		state[path] = entry
		return nil
	}))
	return state
}

func readUnchanged(t *testing.T, base string, opts ReadOptions) (ReadReport, error) {
	t.Helper()
	before := readFixtureState(t, base)
	r, err := Read(t.Context(), opts)
	if !maps.Equal(before, readFixtureState(t, base)) {
		t.Fatal("read changed the fixture")
	}
	if r.Publication.Strategy != "" || r.Publication.State == Validated {
		t.Fatal("read granted publication authority")
	}
	return r, err
}

func checkReadItems(t *testing.T, r ReadReport, want ...ReadItem) {
	t.Helper()
	if len(r.Items) != len(want) {
		t.Fatalf("got %d items, want %d", len(r.Items), len(want))
	}
	for i, item := range r.Items {
		if item.Entry != want[i].Entry || item.Status != want[i].Status {
			t.Errorf("item %d has unexpected path, type, size, digest or status (%s, want %s)", i, item.Status, want[i].Status)
		}
	}
}

func TestReadPrivateInventory(t *testing.T) {
	base := newReadFixture(t)
	chunked := bytes.Repeat([]byte("abcdefg"), 200_001)
	for _, parent := range []string{base, base + "/dest"} {
		for _, name := range []string{"Empty", "Source", "Source/excluded", "Source/日本 😀"} {
			dir := parent + "/" + name
			must(t, os.Mkdir(dir, 0700))
			t.Cleanup(func() { must(t, os.Chmod(dir, 0700)) })
		}
		must(t, os.WriteFile(parent+"/Source/excluded/.DS_Store", []byte("ignored"), 0400))
		must(t, os.WriteFile(parent+"/Source/excluded/._sidecar", []byte("ignored"), 0400))
		must(t, os.WriteFile(parent+"/Source/.hidden", nil, 0400))
		must(t, os.WriteFile(parent+"/Source/日本 😀/file", chunked, 0400))
		for _, name := range []string{"Empty", "Source/excluded", "Source/日本 😀", "Source"} {
			must(t, os.Chmod(parent+"/"+name, 0500))
		}
	}
	must(t, os.Chmod(base+"/dest", 0500))
	t.Cleanup(func() { must(t, os.Chmod(base+"/dest", 0700)) })
	for _, mode := range []ReadMode{DryRun, VerifyOnly} {
		r, err := readUnchanged(t, base, ReadOptions{
			Mode: mode, Sources: []string{base + "/Source", base + "/Empty"}, Destination: base + "/dest",
		})
		if err != nil || !r.Complete || r.Verified != (mode == VerifyOnly) {
			t.Fatalf("%s returned %v, complete=%t verified=%t", mode, err, r.Complete, r.Verified)
		}
		checkReadItems(t, r,
			ReadItem{Entry: Entry{Path: "Empty", Kind: DirectoryEntry}, Status: Identical},
			ReadItem{Entry: Entry{Path: "Source", Kind: DirectoryEntry}, Status: Identical},
			ReadItem{Entry: Entry{Path: "Source/.hidden", Kind: FileEntry, SHA256: sha256.Sum256(nil)}, Status: Identical},
			ReadItem{Entry: Entry{Path: "Source/excluded", Kind: DirectoryEntry}, Status: Identical},
			ReadItem{Entry: Entry{Path: "Source/日本 😀", Kind: DirectoryEntry}, Status: Identical},
			ReadItem{Entry: Entry{Path: "Source/日本 😀/file", Kind: FileEntry, Size: int64(len(chunked)), SHA256: sha256.Sum256(chunked)}, Status: Identical},
		)
	}
}

func TestReadStableDifferences(t *testing.T) {
	base := newReadFixture(t)
	src, dst := base+"/Source", base+"/dest/Source"
	must(t, os.Mkdir(src, 0700))
	must(t, os.Mkdir(dst, 0700))
	must(t, os.Mkdir(src+"/directory", 0700))
	must(t, os.WriteFile(dst+"/directory", nil, 0600))
	must(t, os.WriteFile(src+"/file", nil, 0600))
	must(t, os.Mkdir(dst+"/file", 0700))
	must(t, os.WriteFile(src+"/missing", nil, 0600))
	must(t, os.WriteFile(src+"/same-size", []byte("abc"), 0600))
	must(t, os.WriteFile(dst+"/same-size", []byte("abd"), 0600))
	for _, mode := range []ReadMode{DryRun, VerifyOnly} {
		var want error
		if mode == VerifyOnly {
			want = Mismatch
		}
		r, err := readUnchanged(t, base, ReadOptions{Mode: mode, Sources: []string{src}, Destination: base + "/dest"})
		if err != want || !r.Complete || r.Verified {
			t.Fatalf("%s returned %v, complete=%t verified=%t", mode, err, r.Complete, r.Verified)
		}
		checkReadItems(t, r,
			ReadItem{Entry: Entry{Path: "Source", Kind: DirectoryEntry}, Status: Identical},
			ReadItem{Entry: Entry{Path: "Source/directory", Kind: DirectoryEntry}, Status: Conflict},
			ReadItem{Entry: Entry{Path: "Source/file", Kind: FileEntry, SHA256: sha256.Sum256(nil)}, Status: Conflict},
			ReadItem{Entry: Entry{Path: "Source/missing", Kind: FileEntry, SHA256: sha256.Sum256(nil)}, Status: Missing},
			ReadItem{Entry: Entry{Path: "Source/same-size", Kind: FileEntry, Size: 3, SHA256: sha256.Sum256([]byte("abc"))}, Status: Conflict},
		)
	}
}

func TestReadManifestReference(t *testing.T) {
	base := newReadFixture(t)
	const data = `{"version":1,"entries":[` + testDirectoryJSON + `,{"path":"Source/a","type":"file","size":3,"sha256":"` + testDigest + `"}]}`
	opts := ReadOptions{Mode: VerifyOnly, ManifestIn: base + "/input.json", Destination: base + "/dest"}
	must(t, os.WriteFile(opts.ManifestIn, []byte(data), 0400))
	dst := base + "/dest/Source"
	must(t, os.Mkdir(dst, 0700))
	must(t, os.WriteFile(dst+"/a", []byte("abc"), 0600))
	// Manifest-only verification must work without a source tree.
	for _, withSource := range []bool{false, true} {
		if withSource {
			must(t, os.Mkdir(base+"/Source", 0700))
			must(t, os.WriteFile(base+"/Source/a", []byte("abc"), 0600))
			opts.Sources = []string{base + "/Source"}
		}
		r, err := readUnchanged(t, base, opts)
		if err != nil || !r.Complete || !r.Verified {
			t.Fatalf("with source %t returned %v, complete=%t verified=%t", withSource, err, r.Complete, r.Verified)
		}
		checkReadItems(t, r,
			ReadItem{Entry: Entry{Path: "Source", Kind: DirectoryEntry}, Status: Identical},
			ReadItem{Entry: Entry{Path: "Source/a", Kind: FileEntry, Size: 3, SHA256: sha256.Sum256([]byte("abc"))}, Status: Identical},
		)
	}
	must(t, os.WriteFile(base+"/Source/a", []byte("abd"), 0600))
	if r, err := readUnchanged(t, base, opts); err != ReferenceMismatch || r.Verified || r.Complete {
		t.Fatalf("disagreeing references returned %v, complete=%t verified=%t", err, r.Complete, r.Verified)
	}
	opts.Sources = nil
	must(t, os.WriteFile(dst+"/a", []byte("abd"), 0600))
	if r, err := readUnchanged(t, base, opts); err != Mismatch || !r.Complete || r.Verified {
		t.Fatalf("changed destination returned %v, complete=%t verified=%t", err, r.Complete, r.Verified)
	}
}

func TestReadUnsafeEntries(t *testing.T) {
	for _, where := range []string{"source", "destination", "manifest"} {
		for _, kind := range []string{"symlink", "fifo", "hardlink"} {
			t.Run(where+"/"+kind, func(t *testing.T) {
				base := newReadFixture(t)
				src, dst := base+"/Source", base+"/dest/Source"
				must(t, os.Mkdir(src, 0700))
				must(t, os.Mkdir(dst, 0700))
				opts := ReadOptions{Mode: VerifyOnly, Sources: []string{src}, Destination: base + "/dest"}
				path := src + "/a"
				if where == "destination" {
					must(t, os.WriteFile(path, []byte(testManifestJSON), 0600))
					path = dst + "/a"
				} else if where == "manifest" {
					path = base + "/input.json"
					opts.ManifestIn, opts.Sources = path, nil
				}
				target := base + "/other"
				must(t, os.WriteFile(target, []byte(testManifestJSON), 0600))
				switch kind {
				case "symlink":
					must(t, os.Symlink(target, path))
				case "fifo":
					must(t, unix.Mkfifo(path, 0600))
				case "hardlink":
					must(t, os.Link(target, path))
				}
				if r, err := readUnchanged(t, base, opts); err == nil || err == Mismatch || r.Complete || r.Verified {
					t.Fatalf("unsafe entry returned %v, complete=%t verified=%t", err, r.Complete, r.Verified)
				}
			})
		}
	}
}

func TestReadAmbiguousRoots(t *testing.T) {
	base := newReadFixture(t)
	src, dst, other := base+"/Source", base+"/dest", base+"/other/Source"
	must(t, os.MkdirAll(src+"/nested", 0700))
	must(t, os.MkdirAll(other, 0700))
	for _, tc := range []struct {
		sources []string
		dest    string
		want    error
	}{
		{[]string{src}, src, Overlap},
		{[]string{src}, src + "/nested", Overlap},
		{[]string{src + "/nested"}, src, Overlap},
		{[]string{src, src + "/nested"}, dst, Overlap},
		{[]string{src, other}, dst, Collision},
	} {
		opts := ReadOptions{Mode: DryRun, Sources: tc.sources, Destination: tc.dest}
		if r, err := readUnchanged(t, base, opts); err != tc.want || r.Complete || r.Verified {
			t.Errorf("ambiguous roots returned %v, want %v and incomplete report", err, tc.want)
		}
	}
}
