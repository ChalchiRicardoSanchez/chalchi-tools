package safecopy

import (
	"encoding/binary"
	"testing"
)

func aclRecord(count uint32, entries ...uint32) []byte {
	fields := []uint32{returned | security, 0, 0, 0, 0, 8, securityHeader + uint32(4*len(entries)), 0x012cc16d, 0, 0, 0, 0, 0, 0, 0, 0, count, 0}
	return response(append(fields, entries...)...)
}

func TestACLDistinctions(t *testing.T) {
	for _, tc := range []struct {
		b      []byte
		cause  Reason
		state  ACLState
		reason Reason
	}{
		{nil, AccessDenied, ACLUnavailable, AccessDenied},
		{nil, NotSupported, ACLUnavailable, NotSupported},
		{nil, Truncated, ACLMalformed, Truncated},
		{response(returned, 0, 0, 0, 0, 0, 0), "", ACLOmitted, Omitted},
		{response(returned, 0, 0, 0, 0, 8, 0), "", ACLOmitted, Omitted},
		{response(returned|security, 0, 0, 0, 0, 8, 0), "", ACLMalformed, Malformed},
		{aclRecord(noACL), "", ACLAbsent, ""},
		{aclRecord(0), "", ACLEmpty, ""},
		{aclRecord(1), "", ACLMalformed, Truncated},
		{aclRecord(129), "", ACLMalformed, Malformed},
		{aclRecord(0, 0), "", ACLMalformed, Malformed},
		{aclRecord(1, 1, 1, 1, 1, 3, 4), "", ACLMalformed, Malformed},
		{aclRecord(1, 1, 1, 1, 1, 1, 4), "", ACLPresent, ""},
	} {
		a := decodeACL(tc.b, tc.cause)
		if a.State != tc.state || a.Cause != tc.reason || (a.trust() == "") != (tc.state == ACLAbsent) {
			t.Fatalf("state %d cause %q", a.State, a.Cause)
		}
	}
	for _, rights := range []uint32{4, 16, 32, 64, 256, 1024, 4096, 8192, 1 << 21, 1 << 23} {
		a := decodeACL(aclRecord(2, 1, 2, 3, 4, 2, 4, 1, 2, 3, 4, 0x51, rights), "")
		if a.State != ACLPresent || !a.Deny || !a.Inherited || !a.Inheritable || !a.MutationGrant || a.Entries != 2 || a.trust() != Untrusted {
			t.Fatal("missed inherited mutation grant")
		}
	}
	entries := make([]uint32, 0, 6*maxEntries)
	for range maxEntries {
		entries = append(entries, 1, 2, 3, 4, 2, 4)
	}
	b := aclRecord(maxEntries, entries...)
	if a := decodeACL(b, ""); a.State != ACLPresent || !a.Deny || a.MutationGrant {
		t.Fatal("invalid maximum ACL")
	}
	for n := range len(b) {
		if decodeACL(b[:n], "").Cause != Truncated {
			t.Fatal("truncated response accepted")
		}
	}
	for _, i := range []int{0, 4, 8, 24, 28, 32, 68, 72} {
		b := aclRecord(noACL)
		b[i] ^= 1
		if decodeACL(b, "").trust() == "" {
			t.Fatal("damaged credential accepted")
		}
	}
}

func TestACLCapabilityMask(t *testing.T) {
	for _, bit := range []uint32{0, extendedAttributes, extendedSecurity, extendedAttributes | extendedSecurity} {
		c, ok := decodeCapabilities(capabilities(0, extendedAttributes|extendedSecurity, 0, bit))
		if !ok || (c.ExtendedSecurity == Declared) != (bit&extendedSecurity != 0) || (c.ExtendedAttributes == Declared) != (bit&extendedAttributes != 0) {
			t.Fatal("security and xattr masks coupled")
		}
	}
}

// Replay the APFS response shapes from PHASE_3_BLOCK_A_ACL_RESEARCH.md.
// Even a matching profile and a clear directory trust field cannot override
// incomplete ACL evidence or an explicitly stored ACL.
func TestACLResearchWriteVeto(t *testing.T) {
	omitted := response(returned, 0, 0, 0, 0, 0, 0)
	empty, flagged := aclRecord(0), aclRecord(0)
	binary.LittleEndian.PutUint32(flagged[72:], 0x20000) // ACL_FLAG_NO_INHERIT
	grant := aclRecord(1, 0, 0, 0, 0, 1, 0x44)           // add file and delete child
	if len(omitted) != 32 || len(empty) != 76 || len(grant) != 100 {
		t.Fatal("unexpected APFS fixture layout")
	}
	for _, tc := range []struct {
		name     string
		acl      ACLResult
		state    ACLState
		mutation bool
	}{
		{"omitted", decodeACL(omitted, ""), ACLOmitted, false},
		{"empty", decodeACL(empty, ""), ACLEmpty, false},
		{"empty with inheritance flag", decodeACL(flagged, ""), ACLEmpty, false},
		{"read grant", decodeACL(aclRecord(1, 0, 0, 0, 0, 1, 2), ""), ACLPresent, false},
		{"replacement grant", decodeACL(grant, ""), ACLPresent, true},
		{"inherited deny", decodeACL(aclRecord(1, 0, 0, 0, 0, 0x52, 0x400), ""), ACLPresent, false},
		{"short buffer", decodeACL(grant[:32], ""), ACLMalformed, false},
		{"unsupported", decodeACL(nil, NotSupported), ACLUnavailable, false},
		{"denied", decodeACL(nil, AccessDenied), ACLUnavailable, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.acl.State != tc.state || tc.acl.MutationGrant != tc.mutation || tc.acl.trust() == "" {
				t.Fatal("incorrect ACL classification")
			}
			p, rename, link := scenario()
			p.approved.ACL, p.current.ACL = tc.acl, tc.acl
			got := selectStrategy(p, []ValidationEvidence{rename, link})
			if got.Strategy != "" || got.State == Validated || got.Reason == "" {
				t.Fatal("matching unsafe ACL authorized publication")
			}
		})
	}

	p, rename, _ := scenario()
	p.approved.ACL, p.current.ACL = decodeACL(empty, ""), decodeACL(flagged, "")
	if p.approved.ACL.fingerprint == p.current.ACL.fingerprint {
		t.Fatal("lost empty ACL flag change")
	}
	if got := selectStrategy(p, []ValidationEvidence{rename}); got.Reason != Changed || got.Strategy != "" {
		t.Fatal("changed ACL fingerprint did not invalidate the binding")
	}
}

func FuzzACL(f *testing.F) {
	for _, b := range [][]byte{nil, aclRecord(0), aclRecord(noACL), aclRecord(1, 1, 2, 3, 4, 0x11, 64), response(returned, 0, 0, 0, 0, 0, 0)} {
		f.Add(b)
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		a := decodeACL(b, "")
		if a.trust() == "" {
			if a.State != ACLAbsent || len(b) != 76 || word(b) != 76 || word(b[4:]) != returned|security ||
				word(b[24:]) != 8 || word(b[28:]) != 44 || word(b[32:]) != 0x012cc16d ||
				binary.LittleEndian.Uint32(b[68:]) != noACL || word(b[72:]) != 0 {
				t.Fatal("invalid absence")
			}
		}
		if a.State == ACLPresent && (a.Entries == 0 || a.Entries > 128 || len(b) != 76+24*int(a.Entries)) {
			t.Fatal("invalid ACE count")
		}
	})
}
