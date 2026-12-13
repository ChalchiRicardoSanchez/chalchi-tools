package safecopy

import "crypto/sha256"

// ACLState describes evidence, independently of whether access is permitted.
type ACLState uint8

const (
	ACLUnavailable ACLState = iota
	ACLOmitted
	ACLMalformed
	ACLAbsent
	ACLEmpty
	ACLPresent
)

const (
	InvalidDescriptor Reason = "invalid_descriptor"
	AccessDenied      Reason = "access_denied"
	Malformed         Reason = "malformed_attribute"
	Truncated         Reason = "truncated_attribute"
	Omitted           Reason = "omitted_attribute"
)

// ACLResult omits principal IDs. MutationGrant includes inheritable grants
// and potential grants to any principal. It is not an effective access check.
type ACLResult struct {
	State                                       ACLState
	Cause                                       Reason
	Entries                                     uint32
	Inherited, Inheritable, MutationGrant, Deny bool
	fingerprint                                 [32]byte
}

func (a ACLResult) trust() Reason {
	switch a.State {
	case ACLAbsent:
		if a.Cause == "" {
			return ""
		}
	case ACLEmpty, ACLPresent:
		return Untrusted
	}
	return Unavailable
}

const (
	securityHeader = 44
	aceSize        = 24
	maxEntries     = 128
	noACL          = 0xffffffff
	mutationRights = 0x3574 | 1<<21 | 1<<23 // write, delete, child replacement, security, owner, generic all/write
)

func decodeACL(b []byte, cause Reason) ACLResult {
	bad := ACLResult{State: ACLMalformed, Cause: Malformed}
	short := ACLResult{State: ACLMalformed, Cause: Truncated}
	switch cause {
	case Truncated:
		return short
	case Malformed:
		return bad
	case "":
	default:
		return ACLResult{State: ACLUnavailable, Cause: cause}
	}
	if len(b) < headerSize || uint64(word(b)) > uint64(len(b)) {
		return short
	}
	// XNU can reserve an empty reference even when it omits the bit.
	if p, ok := payload(b, 0, 0); ok {
		if len(p) == 0 || (len(p) == 8 && (word(p) == 0 || word(p) == 8) && word(p[4:]) == 0) {
			return ACLResult{State: ACLOmitted, Cause: Omitted}
		}
		return bad
	}
	p, ok := payload(b, security, 0)
	if !ok {
		return bad
	}
	if len(p) < 8 {
		return short
	}
	if word(p) != 8 {
		return bad
	}
	data := p[8:]
	n := uint64(word(p[4:]))
	if n > uint64(len(data)) {
		return short
	}
	if n != uint64(len(data)) || n == 0 {
		return bad
	}
	if n < securityHeader {
		return short
	}
	if word(data) != 0x012cc16d {
		return bad
	}
	count, flags := word(data[36:]), word(data[40:])
	if count == noACL {
		if n != securityHeader || flags != 0 {
			return bad
		}
		return ACLResult{State: ACLAbsent}
	}
	if count > maxEntries || flags&^0x3ffff != 0 {
		return bad
	}
	want := securityHeader + uint64(count)*aceSize
	if n < want {
		return short
	}
	if n != want {
		return bad
	}
	a := ACLResult{State: ACLEmpty, Entries: count, fingerprint: sha256.Sum256(data)}
	for entry := data[securityHeader:]; len(entry) > 0; entry = entry[aceSize:] {
		flags, rights := word(entry[16:]), word(entry[20:])
		if flags&^0x1ff != 0 || rights&^0x1f03ffe != 0 {
			return bad
		}
		switch flags & 15 {
		case 1:
			a.MutationGrant = a.MutationGrant || rights&mutationRights != 0
		case 2:
			a.Deny = true
		default:
			return bad
		}
		a.State = ACLPresent
		a.Inherited = a.Inherited || flags&0x10 != 0
		a.Inheritable = a.Inheritable || flags&0x60 != 0
	}
	return a
}
