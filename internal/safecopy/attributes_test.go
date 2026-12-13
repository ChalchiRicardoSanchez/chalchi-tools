package safecopy

import (
	"encoding/binary"
	"testing"
)

func response(words ...uint32) []byte {
	b := binary.LittleEndian.AppendUint32(nil, uint32(4*(1+len(words))))
	for _, v := range words {
		b = binary.LittleEndian.AppendUint32(b, v)
	}
	return b
}

func capabilities(format, interfaces, vf, vi uint32) []byte {
	return response(returned, volumeCaps, 0, 0, 0, format, interfaces, 0, 0, vf, vi, 0, 0)
}

func TestValidityMasks(t *testing.T) {
	for _, test := range []struct {
		bits, valid uint32
		want        CapabilityState
	}{
		{0, 0, Unknown}, {0xffffffff, 0, Unknown}, {0, 0xffffffff, Unsupported}, {0xffffffff, 0xffffffff, Declared},
	} {
		c, ok := decodeCapabilities(capabilities(test.bits, test.bits, test.valid, test.valid))
		s := test.want
		if !ok || c != (VolumeCapabilities{s, s, s, s, s, s, s}) {
			t.Fatalf("validity %+v", c)
		}
	}
	c, ok := decodeCapabilities(capabilities(hardLinks|caseSensitive, renameExclusive, casePreserving|caseSensitive, renameExclusive))
	if !ok || c.HardLinks != Unknown || c.CaseSensitive != Declared || c.CasePreserving != Unsupported ||
		c.RenameExclusive != Declared || c.ExtendedAttributes != Unknown || c.NoPermissions != Unknown {
		t.Fatal("crossed masks")
	}
}

func TestMalformedAttributes(t *testing.T) {
	b := capabilities(hardLinks, renameExclusive, hardLinks, renameExclusive)
	for n := 0; n < len(b); n++ {
		if _, ok := decodeCapabilities(b[:n]); ok {
			t.Fatal("truncation accepted")
		}
	}
	for _, i := range []int{0, 4, 8, 12, 16, 20} {
		b[i] ^= 1
		if _, ok := decodeCapabilities(b); ok {
			t.Fatal("extra attribute accepted")
		}
		b[i] ^= 1
	}
	for _, bad := range [][]byte{response(returned, 0, 0, 0, 0), response(0, volumeCaps, 0, 0, 0),
		response(returned, volumeCaps, 0, 0, 0, 1), append(b, 0)} {
		if _, ok := decodeCapabilities(bad); ok {
			t.Fatal("malformed record accepted")
		}
	}
	if decodeVolume(response(returned, volumeUUID, 0, 0, 0, 1, 2, 3, 4))[0] != 1 ||
		decodeVolume(response(returned, 0, 0, 0, 0, 1, 2, 3, 4)) != [16]byte{} {
		t.Fatal("volume UUID")
	}
	if decodeACL(response(returned|security, 0, 0, 0, 0, 8, 0), "").trust() != Unavailable {
		t.Fatal("empty security payload accepted")
	}
	for _, a := range [][]byte{nil, response(returned, 0, 0, 0, 0, 8, 0), response(returned|security, 0, 0, 0, 0, 0xffffffff, 0),
		response(returned|security, 0, 0, 0, 0, 8, 0xffffffff), response(returned|security, 0, 0, 0, 0, 8, 4, 1)} {
		if decodeACL(a, "").trust() != Unavailable {
			t.Fatal("unverified ACL accepted")
		}
	}
	acl := response(returned|security, 0, 0, 0, 0, 8, 44, 0x012cc16d, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	if decodeACL(acl, "").trust() != Untrusted {
		t.Fatal("ACL trusted")
	}
	binary.LittleEndian.PutUint32(acl[68:], 0xffffffff)
	if decodeACL(acl, "").trust() != "" {
		t.Fatal("missing NOACL")
	}
}

func FuzzCapabilities(f *testing.F) {
	f.Add(capabilities(hardLinks, renameExclusive, hardLinks, renameExclusive))
	f.Add(response(returned|security, 0, 0, 0, 0, 8, 0))
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, b []byte) {
		_ = decodeACL(b, "")
		_ = decodeVolume(b)
		c, ok := decodeCapabilities(b)
		if !ok {
			if c != (VolumeCapabilities{}) {
				t.Fatal("partial evidence")
			}
			return
		}
		if len(b) != 56 || (c.RenameExclusive == Declared && word(b[28:])&word(b[44:])&renameExclusive == 0) ||
			(c.HardLinks == Declared && word(b[24:])&word(b[40:])&hardLinks == 0) {
			t.Fatal("invalid declaration")
		}
	})
}
