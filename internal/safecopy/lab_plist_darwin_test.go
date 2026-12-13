package safecopy

import (
	"encoding/xml"
	"io"
	"strings"
)

// Decode the small subset needed from Apple's XML plists. Treat all tool
// output as untrusted. No entity resolution, duplicate keys or type coercion.
type plist map[string]any

const maxToolOutput = 1 << 20

func plistToken(d *xml.Decoder) (xml.Token, error) {
	for {
		t, err := d.Token()
		if err != nil {
			return nil, err
		}
		switch v := t.(type) {
		case xml.CharData:
			if strings.TrimSpace(string(v)) != "" {
				return nil, Malformed
			}
		case xml.Comment:
		default:
			return t, nil
		}
	}
}

func readPlist(raw string) (plist, error) {
	if len(raw) > maxToolOutput {
		return nil, Truncated
	}
	d := xml.NewDecoder(strings.NewReader(raw))
	t, err := plistToken(d)
	for err == nil {
		switch t.(type) {
		case xml.ProcInst, xml.Directive:
			t, err = plistToken(d)
		default:
			goto body
		}
	}
body:
	start, ok := t.(xml.StartElement)
	if err != nil || !ok || start.Name.Local != "plist" {
		return nil, Malformed
	}
	t, err = plistToken(d)
	root, ok := t.(xml.StartElement)
	if err != nil || !ok || root.Name.Local != "dict" {
		return nil, Malformed
	}
	obj, err := plistValue(d, root, 0)
	if err != nil {
		return nil, err
	}
	t, err = plistToken(d)
	if err != nil || t != start.End() {
		return nil, Malformed
	}
	if _, err = plistToken(d); err != io.EOF {
		return nil, Malformed
	}
	return obj.(plist), nil
}

func plistValue(d *xml.Decoder, start xml.StartElement, depth int) (any, error) {
	if depth > 20 || start.Name.Space != "" {
		return nil, Malformed
	}
	name := start.Name.Local
	switch name {
	case "dict", "array":
		m := plist{}
		var a []any
		for {
			t, err := plistToken(d)
			if err != nil {
				return nil, Malformed
			}
			if t == start.End() {
				if name == "array" {
					return a, nil
				}
				return m, nil
			}
			item, ok := t.(xml.StartElement)
			if !ok {
				return nil, Malformed
			}
			var key string
			if name == "dict" {
				if item.Name.Local != "key" || d.DecodeElement(&key, &item) != nil || key == "" {
					return nil, Malformed
				}
				if _, exists := m[key]; exists {
					return nil, Malformed
				}
				t, err = plistToken(d)
				item, ok = t.(xml.StartElement)
				if err != nil || !ok {
					return nil, Malformed
				}
			}
			v, err := plistValue(d, item, depth+1)
			if err != nil {
				return nil, err
			}
			if name == "dict" {
				m[key] = v
			} else {
				a = append(a, v)
			}
		}
	case "string", "true", "false", "integer", "data", "real", "date":
		var value strings.Builder
		for {
			t, err := d.Token()
			if err != nil {
				return nil, Malformed
			}
			if t == start.End() {
				break
			}
			b, ok := t.(xml.CharData)
			if !ok {
				return nil, Malformed
			}
			value.Write(b)
		}
		switch name {
		case "string":
			return value.String(), nil
		case "true", "false":
			if value.Len() != 0 {
				return nil, Malformed
			}
			return name == "true", nil
		default:
			return struct{}{}, nil // unused scalar, never a string or boolean
		}
	}
	return nil, Malformed
}

func (p plist) str(key string) string { v, _ := p[key].(string); return v }
func (p plist) one(key string) plist {
	a, ok := p[key].([]any)
	if !ok || len(a) != 1 {
		return nil
	}
	v, _ := a[0].(plist)
	return v
}
