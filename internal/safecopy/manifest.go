package safecopy

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"io"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// parseManifest streams a version 1 reference into a provisional inventory.
// Discard the whole inventory on error. No entry can authorize a filesystem
// operation while the document, paths and parent relationships are unverified.
func parseManifest(ctx context.Context, r io.Reader, add func(Entry) error) error {
	input := manifestInput{ctx: ctx, source: io.LimitedReader{R: r, N: maxManifestBytes + 1}}
	d := json.NewDecoder(&input)
	d.UseNumber()
	err := manifestDocument(ctx, d, add)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if input.failure != nil {
		return input.failure
	}
	return err
}

// The schema permits no null values. A failed token read also fails every
// comparison below. The input retains any more specific transport failure.
func manifestToken(d *json.Decoder) json.Token {
	t, err := d.Token()
	if err != nil {
		return nil
	}
	return t
}

func manifestDocument(ctx context.Context, d *json.Decoder, add func(Entry) error) error {
	if manifestToken(d) != json.Delim('{') {
		return InvalidManifest
	}
	// The grammar admits only an object, one array and its entry objects.
	// Unknown containers are rejected without descending into them.
	var version, entries bool
	for d.More() {
		switch manifestToken(d) {
		case "version":
			if version || manifestToken(d) != json.Number("1") {
				return InvalidManifest
			}
			version = true
		case "entries":
			if entries || manifestToken(d) != json.Delim('[') {
				return InvalidManifest
			}
			entries = true
			for count := 0; d.More(); count++ {
				if count >= maxEntriesCount {
					return LimitExceeded
				}
				if err := ctx.Err(); err != nil {
					return err
				}
				e, err := manifestEntry(d)
				if err != nil {
					return err
				}
				if err := ctx.Err(); err != nil {
					return err
				}
				if err := add(e); err != nil {
					return err
				}
			}
			if manifestToken(d) != json.Delim(']') {
				return InvalidManifest
			}
		default:
			return InvalidManifest
		}
	}
	if !version || !entries || manifestToken(d) != json.Delim('}') {
		return InvalidManifest
	}
	if _, err := d.Token(); err != io.EOF {
		return InvalidManifest
	}
	return nil
}

func manifestEntry(d *json.Decoder) (Entry, error) {
	var e Entry
	if manifestToken(d) != json.Delim('{') {
		return e, InvalidManifest
	}
	seen := make(map[string]bool, 4)
	for d.More() {
		key, ok := manifestToken(d).(string)
		if !ok || seen[key] {
			return e, InvalidManifest
		}
		seen[key] = true
		switch key {
		case "path":
			path, ok := manifestToken(d).(string)
			if !ok || path == "" {
				return e, InvalidManifest
			}
			if len(path) > maxPathBytes {
				return e, LimitExceeded
			}
			e.Path = path
		case "type":
			switch manifestToken(d) {
			case "directory":
				e.Kind = DirectoryEntry
			case "file":
				e.Kind = FileEntry
			default:
				return e, InvalidManifest
			}
		case "size":
			n, ok := manifestToken(d).(json.Number)
			if !ok || strings.HasPrefix(n.String(), "-") {
				return e, InvalidManifest
			}
			size, err := n.Int64()
			if err != nil {
				return e, InvalidManifest
			}
			e.Size = size
		case "sha256":
			s, ok := manifestToken(d).(string)
			if !ok || len(s) != 2*len(e.SHA256) || strings.ContainsAny(s, "ABCDEF") {
				return e, InvalidManifest
			}
			if _, err := hex.Decode(e.SHA256[:], []byte(s)); err != nil {
				return e, InvalidManifest
			}
		default:
			return e, InvalidManifest
		}
	}
	file := e.Kind == FileEntry
	if manifestToken(d) != json.Delim('}') || !seen["path"] || !seen["type"] ||
		seen["size"] != file || seen["sha256"] != file {
		return e, InvalidManifest
	}
	return e, nil
}

// encoding/json transparently replaces malformed Unicode and buffers entire
// tokens. Check raw strings before decoding and bound each token, including
// unterminated strings and oversized numbers. An ASCII byte may use six bytes
// in JSON when encoded as a Unicode escape.
type manifestInput struct {
	ctx             context.Context
	source          io.LimitedReader
	failure         error
	quoted, escaped bool
	space           bool
	token           [6 * maxPathBytes]byte
	n               int
}

func (m *manifestInput) Read(p []byte) (int, error) {
	for m.failure == nil {
		if err := m.ctx.Err(); err != nil {
			return 0, err
		}
		n, err := m.source.Read(p)
		switch {
		case m.source.N == 0:
			m.failure = LimitExceeded
		case err != nil && err != io.EOF || n == 0 && err == nil && len(p) > 0:
			m.failure = Unavailable
		case n == 0:
			return 0, err
		default:
			n, m.failure = m.check(p[:n])
			if m.failure == nil && (n != 0 || err != nil) {
				return n, err
			}
		}
	}
	return 0, m.failure
}

func (m *manifestInput) check(p []byte) (int, error) {
	// Decoder.Token can buffer all whitespace preceding the next token.
	// Collapse runs after counting the original bytes. Keep one separator
	// so split numbers remain invalid and preserve every byte in strings.
	out := 0
	for _, b := range p {
		space := !m.quoted && (b == ' ' || b == '\t' || b == '\r' || b == '\n')
		if space && m.space {
			continue
		}
		m.space = space
		p[out] = b
		out++
		if !m.quoted {
			switch b {
			case '"':
				m.quoted = true
			case ' ', '\t', '\r', '\n', '{', '}', '[', ']', ':', ',':
			default:
				m.n++
				if m.n > len(m.token) {
					return 0, LimitExceeded
				}
				continue
			}
			m.n = 0
			continue
		}
		if !m.escaped && b == '"' {
			if !manifestUnicode(m.token[:m.n]) {
				return 0, InvalidManifest
			}
			m.quoted = false
			m.n = 0
			continue
		}
		if m.n == len(m.token) {
			return 0, LimitExceeded
		}
		m.token[m.n] = b
		m.n++
		m.escaped = !m.escaped && b == '\\'
	}
	return out, nil
}

func manifestUnicode(raw []byte) bool {
	if !utf8.Valid(raw) {
		return false
	}
	for {
		i := bytes.IndexByte(raw, '\\')
		if i < 0 {
			return true
		}
		if len(raw)-i < 2 {
			return false
		}
		raw = raw[i+1:]
		if raw[0] != 'u' {
			raw = raw[1:]
			continue
		}
		if len(raw) < 5 {
			return false
		}
		a, err := strconv.ParseUint(string(raw[1:5]), 16, 16)
		if err != nil {
			return false
		}
		raw = raw[5:]
		if utf16.IsSurrogate(rune(a)) {
			if len(raw) < 6 || raw[0] != '\\' || raw[1] != 'u' {
				return false
			}
			b, err := strconv.ParseUint(string(raw[2:6]), 16, 16)
			if err != nil || utf16.DecodeRune(rune(a), rune(b)) == utf8.RuneError {
				return false
			}
			raw = raw[6:]
		}
	}
}
