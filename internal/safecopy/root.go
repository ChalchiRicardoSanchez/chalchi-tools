package safecopy

// RootKind is set only on a revalidated absolute root. A subdirectory is
// a candidate for policy evaluation, never a grant of write authority.
type RootKind uint8

const (
	ObservationOnly RootKind = iota
	VolumeRoot
	SubdirectoryRoot
)

// Observation contains private, transient values. A successful inspection
// only means that a read succeeded. A nonempty Trust blocks future writes.
type Observation struct {
	directory    bool
	RootKind     RootKind
	ACL          ACLResult
	Access       bool // Existing destination access or ancestor search check.
	ReadAccess   bool // Directory enumeration and search, independent of W_OK.
	File         FileIdentity
	Mount        MountIdentity
	Capabilities VolumeCapabilities
	Trust        Reason
}

// Root retains an anchor for the caller. Use sequentially and close once.
type Root struct {
	path   string
	anchor *anchor
	chain  []Observation
}

type anchor struct {
	fd     int
	closed bool
}

func sameBinding(a, b Observation) bool {
	if !a.directory || !b.directory || !a.File.sameDirectory(b.File) {
		return false
	}
	a.File = b.File
	return a == b
}
