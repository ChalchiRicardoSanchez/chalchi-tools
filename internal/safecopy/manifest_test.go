package safecopy

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
	"unicode/utf8"
)

const testDigest = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
const testDirectoryJSON = `{"path":"Source","type":"directory"}`
const testManifestJSON = `{"version":1,"entries":[` + testDirectoryJSON + `]}`

func TestManifestReader(t *testing.T) {
	const data = `{"entries":[` + testDirectoryJSON + `,{"sha256":"` + testDigest +
		`","size":3,"type":"file","path":"Source/日本-\ud83d\ude00-\ufffd-\\ud800-\""}],"version":1}`
	for _, r := range []io.Reader{
		strings.NewReader(data + "\n\t "),
		iotest.OneByteReader(strings.NewReader(data)),
		iotest.DataErrReader(strings.NewReader(data)),
	} {
		var entries []Entry
		err := parseManifest(t.Context(), r, func(e Entry) error {
			entries = append(entries, e)
			return nil
		})
		if err != nil || len(entries) != 2 ||
			entries[0] != (Entry{Path: "Source", Kind: DirectoryEntry}) ||
			entries[1] != (Entry{Path: `Source/日本-😀-�-\ud800-"`, Kind: FileEntry, Size: 3, SHA256: sha256.Sum256([]byte("abc"))}) {
			t.Fatalf("unexpected decoded reference, error %v", err)
		}
	}
}

func TestManifestWhitespace(t *testing.T) {
	padding := strings.Repeat("\t \r\n", maxPathBytes)
	const path = "Source   Name"
	compact := strings.Replace(testManifestJSON, "Source", path, 1)
	data := padding + strings.Replace(compact, ":", ":"+padding, 1) + padding
	err := parseManifest(t.Context(), iotest.OneByteReader(strings.NewReader(data)), func(e Entry) error {
		if e.Path != path {
			t.Fatal("changed whitespace inside path")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	m := &manifestInput{ctx: t.Context(), source: io.LimitedReader{R: strings.NewReader(data), N: maxManifestBytes + 1}}
	if n, err := io.Copy(io.Discard, m); err != nil || n != int64(len(compact)+3) {
		t.Fatalf("compacted to %d bytes, error %v", n, err)
	}
}

func TestInvalidManifest(t *testing.T) {
	const file = `"type":"file","path":"a","size":3,"sha256":"` + testDigest + `"`
	doc := func(fields string) string { return `{"version":1,"entries":[{` + fields + `}]}` }
	invalid := []string{
		"", "{", "{}", "null", "[]", "\xef\xbb\xbf" + testManifestJSON,
		testManifestJSON + testManifestJSON, testManifestJSON + "x", testManifestJSON + "{",
		`{"version":1}`, `{"entries":[]}`, `{"Version":1,"entries":[]}`,
		`{"version":2,"entries":[]}`, `{"version":"1","entries":[]}`,
		`{"version":1.0,"entries":[]}`, `{"version":1,"entries":null}`,
		`{"version":1,"entries":[],"unknown":0}`, `{"version":1,"entries":[],"entries":[]}`,
		`{"version":1,"\u0076ersion":1,"entries":[]}`, `{"version":1,"entries":[null]}`,
		`{"version":1,"entries":[[[[[[[[[[]]]]]]]]]]}`,
		doc(""), doc(`"path":"a"`), doc(`"type":"file"`), doc(`"path":null,"type":"file"`),
		doc(`"path":"a","type":"symlink"`), doc(`"path":"","type":"directory"`),
		doc(`"type":"directory","path":"a","size":0`), doc(`"type":"file","path":"a","size":1`),
		doc(`"type":"file","path":"a","sha256":"` + testDigest + `"`),
		doc(file + `,"extra":false`), doc(file + `,"p\u0061th":"b"`), doc(file + `,"size":0`),
		doc(file + `,"type":"file"`), doc(file + `,"sha256":"` + testDigest + `"`),
		doc(file + `,`),
	}
	for _, size := range []string{"-1", "-0", "1e3", "0.1", "01", "1  0", "9223372036854775808", `"42"`, "null", "true", "[]"} {
		invalid = append(invalid, doc(strings.Replace(file, `"size":3`, `"size":`+size, 1)))
	}
	for _, digest := range []string{"", testDigest[:63], testDigest + "e", strings.ToUpper(testDigest), strings.Repeat("g", 64)} {
		invalid = append(invalid, doc(strings.Replace(file, testDigest, digest, 1)))
	}
	for _, path := range []string{"\xff", "\xc0\x80", "\xed\xa0\x80", `\ud800`, `\udc00`, `\ud800\u0041`, `\ud800\ud800`, `\ud800\\udc00`} {
		invalid = append(invalid, doc(`"type":"directory","path":"`+path+`"`))
	}
	for i, data := range invalid {
		if err := parseManifest(t.Context(), iotest.OneByteReader(strings.NewReader(data)), func(Entry) error { return nil }); err != InvalidManifest {
			t.Errorf("input %d returned %v", i, err)
		}
	}
}

func TestManifestBounds(t *testing.T) {
	discard := func(Entry) error { return nil }
	for _, tc := range []struct {
		path string
		want error
	}{
		{strings.Repeat(`\u0061`, maxPathBytes), nil},
		{strings.Repeat("a", maxPathBytes+1), LimitExceeded},
		{strings.Repeat(`\u0061`, maxPathBytes+1), LimitExceeded},
	} {
		data := strings.Replace(testManifestJSON, "Source", tc.path, 1)
		if err := parseManifest(t.Context(), strings.NewReader(data), discard); err != tc.want {
			t.Fatalf("path length error %v", err)
		}
	}
	data := `{"version":1,"entries":[` + strings.Repeat(testDirectoryJSON+",", maxEntriesCount) + testDirectoryJSON + "]}"
	count := 0
	err := parseManifest(t.Context(), strings.NewReader(data), func(Entry) error { count++; return nil })
	if err != LimitExceeded || count != maxEntriesCount {
		t.Fatalf("entry bound returned %v after %d entries", err, count)
	}
	// Exercise the same encoded-byte gate with a reduced allowance.
	for _, extra := range []string{"", " "} {
		m := &manifestInput{ctx: t.Context(), source: io.LimitedReader{R: strings.NewReader(testManifestJSON + extra), N: int64(len(testManifestJSON) + 1)}}
		_, err := io.Copy(io.Discard, m)
		if extra == "" && err != nil || extra != "" && err != LimitExceeded {
			t.Fatalf("encoded-byte bound returned %v", err)
		}
	}
}

func TestManifestInterruptions(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	calls := 0
	data := `{"version":1,"entries":[` + testDirectoryJSON + "," + testDirectoryJSON + "]}"
	err := parseManifest(ctx, strings.NewReader(data), func(Entry) error { calls++; cancel(); return nil })
	if err != context.Canceled || calls != 1 {
		t.Fatal("continued after cancellation")
	}
	err = parseManifest(t.Context(), strings.NewReader(data), func(Entry) error { return Changed })
	if err != Changed {
		t.Fatal("lost inventory error")
	}
	broken := io.MultiReader(strings.NewReader(testManifestJSON), iotest.ErrReader(errors.New("private failure")))
	if err := parseManifest(t.Context(), broken, func(Entry) error { return nil }); err != Unavailable {
		t.Fatal("lost or disclosed read failure")
	}
}

func FuzzManifest(f *testing.F) {
	for _, data := range []string{testManifestJSON, "{}", `{"version":1,"entries":[]}`, strings.Replace(testManifestJSON, "Source", `\udc00`, 1)} {
		f.Add([]byte(data))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		count := 0
		err := parseManifest(t.Context(), bytes.NewReader(data), func(e Entry) error {
			count++
			if count > maxEntriesCount || len(e.Path) > maxPathBytes || e.Path == "" || !utf8.ValidString(e.Path) ||
				e.Size < 0 || (e.Kind != FileEntry && e.Kind != DirectoryEntry) {
				t.Fatal("invalid provisional entry")
			}
			return nil
		})
		if err == nil && (!json.Valid(data) || !utf8.Valid(data) || len(data) > maxManifestBytes) {
			t.Fatal("accepted invalid document")
		}
	})
}
