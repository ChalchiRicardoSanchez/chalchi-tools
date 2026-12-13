// Package safecopy contains read-only filesystem observations and preflight
// policy. There is no production publication path or approved evidence catalog.
package safecopy

// The zero state is unknown, including on builds without capability queries.
type CapabilityState uint8

const (
	Unknown CapabilityState = iota
	Declared
	Validated
	Unsupported
	Unsafe
)

func (s CapabilityState) String() string {
	switch s {
	case Declared:
		return "declared"
	case Validated:
		return "validated"
	case Unsupported:
		return "unsupported"
	case Unsafe:
		return "unsafe"
	default:
		return "unknown"
	}
}

// Reason is safe to render without OS errors, names or device identifiers.
type Reason string

const (
	Unavailable  Reason = "evidence_unavailable"
	Incompatible Reason = "incompatible_mount"
	Untrusted    Reason = "untrusted_directory"
	Changed      Reason = "identity_changed"
	InvalidPath  Reason = "unsafe_path"
	NotSupported Reason = "unsupported"
	Uncertain    Reason = "publication_uncertain"
)

func (r Reason) Error() string { return string(r) }

// FileIdentity includes change signals for regular files. Directory timestamps,
// size and link count can change when unrelated children are added.
type FileIdentity struct {
	Device                          int32
	Inode                           uint64
	Generation, Owner, Group, Flags uint32
	Mode, Links                     uint16
	Size                            int64
	Modified, Changed, Created      [2]int64
}

func (f FileIdentity) sameDirectory(g FileIdentity) bool {
	f.Modified, f.Changed, f.Size, f.Links = g.Modified, g.Changed, g.Size, g.Links
	return f.Inode != 0 && f == g
}

// MountIdentity is process-local. Never serialize or log these observations.
type MountIdentity struct {
	Filesystem                    string
	Subtype, Flags, ExtendedFlags uint32
	FSID                          [2]int32
	Device                        int32
	Volume                        [16]byte
}

func (m MountIdentity) complete() bool {
	return m.Filesystem != "" && m.Device != 0 && m.FSID != [2]int32{} && m.Volume != [16]byte{}
}

type VolumeCapabilities struct {
	RenameExclusive, HardLinks                                                         CapabilityState
	CaseSensitive, CasePreserving, ExtendedAttributes, NoPermissions, ExtendedSecurity CapabilityState
}

type PublicationStrategy string

const (
	RenameExclusive PublicationStrategy = "rename_excl"
	Link            PublicationStrategy = "linkat"
)

// Only a reviewed in-package record can bind results to the precise platform
// and driver settings. Generic statfs flags alone cannot describe a driver.
type profile struct {
	filesystem, driver, driverBuild, osBuild, architecture string
	subtype, flags, extendedFlags                          uint32
	options, securityPolicy                                string
	capabilities                                           VolumeCapabilities
}

type ValidationEvidence struct {
	target   profile
	strategy PublicationStrategy
	state    CapabilityState
	review   string
}

type SafetyDecision struct {
	State    CapabilityState
	Strategy PublicationStrategy
	Reason   Reason
}

type preflight struct {
	approved, current Observation
	target            profile
	locked            PublicationStrategy
	uncertain         bool
}

func deny(state CapabilityState, reason Reason) SafetyDecision {
	return SafetyDecision{State: state, Reason: reason}
}

// selectStrategy is pure. A locked strategy can only be rechecked. Any
// uncertainty ends selection even if another strategy has passed a review.
func selectStrategy(p preflight, records []ValidationEvidence) SafetyDecision {
	if p.uncertain {
		return deny(Unsafe, Uncertain)
	}
	if !sameBinding(p.current, p.approved) {
		return deny(Unsafe, Changed)
	}
	if p.current.RootKind != SubdirectoryRoot {
		return deny(Unsafe, InvalidPath)
	}
	if p.current.Trust != "" {
		switch p.current.Trust {
		case Unavailable:
			return deny(Unknown, Unavailable)
		case NotSupported:
			return deny(Unsupported, NotSupported)
		default:
			return deny(Unsafe, p.current.Trust)
		}
	}
	m, t, c := p.current.Mount, p.target, p.current.Capabilities
	if !m.complete() || t.driver == "" || t.driverBuild == "" || t.osBuild == "" ||
		t.architecture == "" || t.options == "" || t.securityPolicy == "" {
		return deny(Unknown, Unavailable)
	}
	if m.Filesystem != t.filesystem || m.Subtype != t.subtype || m.Flags != t.flags ||
		m.ExtendedFlags != t.extendedFlags || t.capabilities != c ||
		(p.locked != "" && p.locked != RenameExclusive && p.locked != Link) {
		return deny(Unsafe, Incompatible)
	}
	for _, s := range []CapabilityState{c.RenameExclusive, c.HardLinks, c.CaseSensitive, c.CasePreserving, c.NoPermissions, c.ExtendedAttributes, c.ExtendedSecurity} {
		if s != Declared && s != Unsupported && s != Unknown {
			return deny(Unsafe, Incompatible)
		}
	}
	if c.NoPermissions == Declared || c.CasePreserving == Unsupported || c.ExtendedSecurity == Unsupported {
		return deny(Unsafe, Incompatible)
	}
	if c.ExtendedSecurity != Declared || p.current.ACL.trust() != "" || c.NoPermissions == Unknown || c.CasePreserving == Unknown || c.CaseSensitive == Unknown || c.ExtendedAttributes == Unknown {
		return deny(Unknown, Unavailable)
	}
	// A conflicting or unsafe review for this profile vetoes the whole profile.
	var renameOK, linkOK bool
	for _, r := range records {
		if r.target != t {
			continue
		}
		if r.state != Validated || r.review == "" {
			return deny(Unsafe, Incompatible)
		}
		switch {
		case r.strategy == RenameExclusive && c.RenameExclusive == Declared:
			renameOK = true
		case r.strategy == Link && c.HardLinks == Declared:
			linkOK = true
		default:
			return deny(Unsafe, Incompatible)
		}
	}
	switch {
	case renameOK && (p.locked == "" || p.locked == RenameExclusive):
		return SafetyDecision{State: Validated, Strategy: RenameExclusive}
	case linkOK && (p.locked == "" || p.locked == Link):
		return SafetyDecision{State: Validated, Strategy: Link}
	case p.locked != "":
		return deny(Unsafe, Changed)
	case c.RenameExclusive == Declared || c.HardLinks == Declared:
		return deny(Declared, Unavailable)
	case c.RenameExclusive == Unsupported && c.HardLinks == Unsupported:
		return deny(Unsupported, NotSupported)
	default:
		return deny(Unknown, Unavailable)
	}
}
