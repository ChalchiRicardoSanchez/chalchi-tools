package safecopy

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

const readOnly = unix.O_RDONLY | unix.O_NOFOLLOW | unix.O_NONBLOCK | unix.O_NOCTTY | unix.O_CLOEXEC

func identity(s *unix.Stat_t) FileIdentity {
	return FileIdentity{
		Device: s.Dev, Inode: s.Ino, Generation: s.Gen, Owner: s.Uid, Group: s.Gid,
		Mode: s.Mode, Links: s.Nlink, Flags: s.Flags, Size: s.Size,
		Modified: [2]int64{s.Mtim.Sec, s.Mtim.Nsec},
		Changed:  [2]int64{s.Ctim.Sec, s.Ctim.Nsec},
		Created:  [2]int64{s.Btim.Sec, s.Btim.Nsec},
	}
}

func directoryTrust(o Observation, uid uint32, destination bool, access bool) Reason {
	m, f := o.Mount, o.File
	if m.Flags&unix.MNT_LOCAL == 0 || m.Flags&(unix.MNT_IGNORE_OWNERSHIP|unix.MNT_UNION) != 0 ||
		o.Capabilities.NoPermissions == Declared ||
		(destination && m.Flags&(unix.MNT_RDONLY|unix.MNT_SNAPSHOT) != 0) {
		return Incompatible
	}
	if !access || f.Mode&unix.S_IFMT != unix.S_IFDIR || f.Mode&0022 != 0 ||
		(f.Owner != uid && (destination || f.Owner != 0)) ||
		(destination && (f.Mode&0700 != 0700 ||
			f.Flags&(unix.UF_IMMUTABLE|unix.SF_IMMUTABLE|unix.UF_APPEND|unix.SF_APPEND|unix.SF_NOUNLINK) != 0)) {
		return Untrusted
	}
	if acl := o.ACL.trust(); acl != "" {
		return acl
	}
	if !m.complete() || o.Capabilities.NoPermissions != Unsupported || o.Capabilities.ExtendedSecurity != Declared {
		return Unavailable
	}
	return ""
}

func observe(fd int, destination bool) (Observation, error) {
	var s unix.Stat_t
	var fs unix.Statfs_t
	if unix.Fstat(fd, &s) != nil || s.Ino == 0 || s.Nlink == 0 || unix.Fstatfs(fd, &fs) != nil {
		return Observation{}, Unavailable
	}
	id, caps := readVolume(fd)
	o := Observation{
		File: identity(&s), Capabilities: caps,
		Mount: MountIdentity{Filesystem: unix.ByteSliceToString(fs.Fstypename[:]), Subtype: fs.Fssubtype,
			Flags: fs.Flags, ExtendedFlags: fs.Flags_ext, FSID: fs.Fsid.Val, Device: s.Dev, Volume: id},
	}
	o.ACL = readACL(fd)
	if s.Mode&unix.S_IFMT == unix.S_IFDIR {
		o.ReadAccess = unix.Faccessat(fd, ".", unix.R_OK|unix.X_OK, unix.AT_EACCESS) == nil
		mode := uint32(unix.X_OK)
		if destination {
			mode |= unix.R_OK | unix.W_OK
		}
		o.Access = unix.Faccessat(fd, ".", mode, unix.AT_EACCESS) == nil
		o.directory = true
		o.Trust = directoryTrust(o, uint32(os.Geteuid()), destination, o.Access)
	}
	return o, nil
}

func sameEntry(a, b FileIdentity) bool {
	if a.Mode&unix.S_IFMT == unix.S_IFDIR {
		return a.sameDirectory(b)
	}
	return a == b
}

// component is called only with a checked single name. Never open a known
// special node. O_NONBLOCK reduces exposure if a FIFO replaces a regular file.
func component(parent int, name string, directory, destination bool) (int, Observation, error) {
	return componentOn(parent,name,directory,destination,nil)
}

const missingName Reason = "missing_name"

func lookupFailure(err error) Reason {
	if err==unix.EACCES || err==unix.EPERM{return AccessDenied}
	return Unavailable
}

// A device mismatch is visible before open. The held descriptor must
// independently agree on the full mount before enumeration or content I/O.
func componentOn(parent int, name string, directory, destination bool, expected *MountIdentity) (int, Observation, error) {
	var s unix.Stat_t
	if err:=unix.Fstatat(parent, name, &s, unix.AT_SYMLINK_NOFOLLOW);err!=nil {
		if err==unix.ENOENT && expected!=nil {return -1, Observation{}, missingName}
		return -1, Observation{}, lookupFailure(err)
	}
	if expected!=nil && s.Dev!=expected.Device {
		return -1, Observation{}, Incompatible
	}
	flags := readOnly
	switch s.Mode & unix.S_IFMT {
	case unix.S_IFDIR:
		flags |= unix.O_DIRECTORY
	case unix.S_IFREG:
		if directory {
			return -1, Observation{}, InvalidPath
		}
	default:
		return -1, Observation{}, InvalidPath
	}
	fd, err := unix.Openat(parent, name, flags, 0)
	if err != nil {
		if err==unix.ENOENT || err==unix.ELOOP || err==unix.ENOTDIR {return -1,Observation{},Changed}
		return -1, Observation{}, lookupFailure(err)
	}
	o, err := observe(fd, destination)
	if err==nil && expected!=nil && o.Mount!=*expected{err=Incompatible}
	if err != nil || !sameEntry(identity(&s), o.File) ||
		unix.Fstatat(parent, name, &s, unix.AT_SYMLINK_NOFOLLOW) != nil || !sameEntry(o.File, identity(&s)) {
		unix.Close(fd)
		if err != nil {
			return -1, Observation{}, err
		}
		return -1, Observation{}, Changed
	}
	return fd, o, nil
}

func inheritTrust(child *Observation, parent Reason) {
	if child.Trust == "" || (child.Trust == Unavailable && parent != "") {
		child.Trust = parent
	}
}

// Only the initial absolute chain may lead onto the specified volume.
// A rewalk stops at the first difference, before descending below it.
func openChain(path string, expected []Observation) (int, []Observation, error) {
	fd, err := unix.Open("/", readOnly|unix.O_DIRECTORY, 0)
	if err != nil {
		return -1, nil, Unavailable
	}
	names := strings.Split(path, "/") // initial empty element represents /
	chain := make([]Observation, 0, len(names))
	for i, name := range names {
		var o Observation
		if i == 0 {
			o, err = observe(fd, false)
		} else {
			parent := fd
			fd, o, err = component(parent, name, true, i == len(names)-1)
			unix.Close(parent)
			inheritTrust(&o, chain[i-1].Trust)
		}
		if err != nil {
			if fd >= 0 {
				unix.Close(fd)
			}
			return -1, nil, err
		}
		if expected != nil && !sameBinding(expected[i], o) {
			unix.Close(fd)
			return -1, nil, Changed
		}
		chain = append(chain, o)
	}
	return fd, chain, nil
}

// OpenRoot requires a clean, existing absolute directory with no linked component.
func OpenRoot(path string) (*Root, error) {
	if path == "/" || !filepath.IsAbs(path) || filepath.Clean(path) != path || strings.IndexByte(path, 0) >= 0 {
		return nil, InvalidPath
	}
	fd, chain, err := openChain(path, nil)
	if err != nil {
		return nil, err
	}
	return &Root{path: path, anchor: &anchor{fd: fd}, chain: chain}, nil
}

func (r *Root) Close() error {
	if r == nil || r.anchor == nil || r.anchor.closed {
		return Unavailable
	}
	r.anchor.closed = true
	if unix.Close(r.anchor.fd) != nil {
		return Unavailable
	}
	return nil
}

func (r *Root) Revalidate() (Observation, error) {
	if r == nil || r.anchor == nil || r.anchor.closed {
		return Observation{}, Unavailable
	}
	fd, chain, err := openChain(r.path, r.chain)
	if err != nil {
		return Observation{}, Changed
	}
	unix.Close(fd)
	o, err := observe(r.anchor.fd, true)
	if err != nil {
		return Observation{}, err
	}
	inheritTrust(&o, chain[len(chain)-2].Trust)
	if !sameBinding(chain[len(chain)-1], o) {
		return Observation{}, Changed
	}
	o.RootKind = classifyRoot(chain[len(chain)-2].Mount, o.Mount)
	return o, nil
}

func classifyRoot(parent, child MountIdentity) RootKind {
	if !parent.complete() || !child.complete() {
		return ObservationOnly
	}
	if parent != child {
		return VolumeRoot
	}
	return SubdirectoryRoot
}

// Inspect retains each opened object until the complete binding has been
// checked a second time. A result never reserves a name.
func (r *Root) Inspect(path string) (Observation, error) {
	walk, err := r.openRelative(path)
	if err != nil {
		return Observation{}, err
	}
	defer walk.close()
	return walk.revalidate()
}

type relativeEntry struct {
	name string
	fd   int
	seen Observation
}

type relativeWalk struct {
	root    *Root
	entries []relativeEntry
}

func (w *relativeWalk) close() {
	for _, e := range w.entries {
		unix.Close(e.fd)
	}
	w.entries = nil
}

func (r *Root) openRelative(path string) (*relativeWalk, error) {
	if !filepath.IsLocal(path) || path == "." || filepath.Clean(path) != path || strings.IndexByte(path, 0) >= 0 ||
		len(path) > maxPathBytes || strings.Count(path, "/") >= maxComponents {
		return nil, InvalidPath
	}
	base, err := r.Revalidate()
	if err != nil {
		return nil, err
	}
	w := &relativeWalk{root: r}
	parent, trust := r.anchor.fd, base.Trust
	names := strings.Split(path, "/")
	for i, name := range names {
		fd, o, err := componentOn(parent, name, i < len(names)-1, true, &base.Mount)
		if err != nil {
			w.close()
			return nil, err
		}
		inheritTrust(&o, trust)
		w.entries = append(w.entries, relativeEntry{name, fd, o})
		if o.Mount != base.Mount || o.Capabilities != base.Capabilities {
			w.close()
			return nil, Changed
		}
		parent, trust = fd, o.Trust
	}
	return w, nil
}

func (w *relativeWalk) revalidate() (Observation, error) {
	if len(w.entries) == 0 {
		return Observation{}, Unavailable
	}
	return w.check(nil)
}

// A read session also checks directory child-change signals. Ordinary
// inspection only needs stable bindings and may tolerate sibling changes.
func (w *relativeWalk) check(top *Observation) (Observation, error) {
	o, err := w.root.Revalidate()
	if err != nil {
		return Observation{}, err
	}
	if top != nil && o != *top {
		return Observation{}, Changed
	}
	if len(w.entries) == 0 {
		return o, nil
	}
	parent := w.root.anchor.fd
	for _, e := range w.entries {
		var named unix.Stat_t
		now, err := observe(e.fd, true)
		if err != nil || unix.Fstatat(parent, e.name, &named, unix.AT_SYMLINK_NOFOLLOW) != nil ||
			!sameEntry(now.File, identity(&named)) || top != nil && now.File != identity(&named) {
			return Observation{}, Changed
		}
		inheritTrust(&now, o.Trust)
		if now != e.seen && (top != nil || !sameBinding(now, e.seen)) {
			return Observation{}, Changed
		}
		parent, o = e.fd, now
	}
	last, err := w.root.Revalidate()
	if err != nil {
		return Observation{}, err
	}
	if top != nil && last != *top {
		return Observation{}, Changed
	}
	return o, nil
}
