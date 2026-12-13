package safecopy

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

// This operation-scoped approval is an operator interlock, not proof of
// storage identity. No path or device is accepted in the request.
type imageKind struct {
	format, filesystem string
	sensitivity        CapabilityState
}

type labPermit struct {
	kind, nonce, approval string
	uid                   int
	expiry                int64
}

var noncePattern = regexp.MustCompile("^[0-9a-f]{32}$")

func (p labPermit) authorize(uid int, now time.Time) (imageKind, bool) {
	if uid <= 0 || uid != p.uid || !noncePattern.MatchString(p.nonce) || p.expiry <= now.Unix() ||
		p.expiry > now.Add(2*time.Hour).Unix() ||
		p.approval != fmt.Sprintf("ISOLATED-V2-%d-%s-%s-%d", uid, p.kind, p.nonce, p.expiry) {
		return imageKind{}, false
	}
	switch p.kind {
	case "APFS":
		return imageKind{"APFS", "apfs", Unsupported}, true
	case "APFSX":
		return imageKind{"APFSX", "apfs", Declared}, true
	case "TUXERA":
		return imageKind{"Tuxera NTFS", "tuxera_ntfs", Unknown}, true
	case "EXFAT":
		return imageKind{"ExFAT", "exfat", Unknown}, true
	default:
		return imageKind{}, false
	}
}

const tuxeraID = "com.tuxera.filesystems.tuxera_ntfs"

func activeTuxera(bundleID, version, loaded string) bool {
	fields := strings.Fields(loaded)
	if bundleID != "com.tuxera.filesystems.util.tuxera_ntfs" || version != "2027.0.1" ||
		strings.Contains(strings.TrimSpace(loaded), "\n") || strings.Count(loaded, tuxeraID) != 1 {
		return false
	}
	for i, v := range fields {
		if v == tuxeraID && i+1 < len(fields) && fields[i+1] == "(2023.5.23)" {
			return true
		}
	}
	return false
}

// Isolation is independent of production publication capability. All
// security observations, including ACL evidence, must be positive.
func labSecurity(o Observation) bool {
	return o.Mount.complete() && o.Mount.Flags&unix.MNT_LOCAL != 0 &&
		o.Mount.Flags&(unix.MNT_UNION|unix.MNT_IGNORE_OWNERSHIP|unix.MNT_REMOVABLE) == 0 &&
		o.Capabilities.NoPermissions == Unsupported && o.Capabilities.ExtendedSecurity == Declared &&
		o.ACL.trust() == ""
}

func labDirectory(o Observation, uid uint32, private bool) bool {
	if !o.directory || !o.Access || o.File.Inode == 0 || o.File.Mode&unix.S_IFMT != unix.S_IFDIR ||
		!labSecurity(o) || o.Mount.Flags&(unix.MNT_RDONLY|unix.MNT_SNAPSHOT) != 0 ||
		o.File.Flags&(unix.UF_IMMUTABLE|unix.SF_IMMUTABLE|unix.UF_APPEND|unix.SF_APPEND|unix.SF_NOUNLINK) != 0 {
		return false
	}
	if private {
		return o.File.Owner == uid && o.File.Mode&07777 == 0700
	}
	return (o.File.Owner == uid || o.File.Owner == 0) && o.File.Mode&0022 == 0
}

func labHost(chain []Observation, root Observation) bool {
	if len(chain) != 3 || root.Mount != chain[1].Mount || root.Mount.Filesystem != "apfs" ||
		!root.directory || !root.Access || root.File.Owner != 0 || root.File.Mode != unix.S_IFDIR|01777 ||
		!labSecurity(root) || root.Mount.Flags&(unix.MNT_RDONLY|unix.MNT_SNAPSHOT) != 0 {
		return false
	}
	for _, o := range chain[:2] {
		if !o.directory || !o.Access || o.File.Owner != 0 || o.File.Mode&0022 != 0 || !labSecurity(o) {
			return false
		}
	}
	return true
}

func isolatedMount(k imageKind, uid uint32, host, mounted Observation) bool {
	m := mounted.Mount
	return mounted.RootKind == VolumeRoot && labDirectory(mounted, uid, false) &&
		m.Filesystem == k.filesystem && m.Device != host.Mount.Device && m.FSID != host.Mount.FSID && m.Volume != host.Mount.Volume &&
		(k.sensitivity == Unknown || mounted.Capabilities.CaseSensitive == k.sensitivity)
}

func ownedImage(parent, file Observation, uid uint32) bool {
	return labDirectory(parent, uid, true) && parent.Mount == file.Mount && labSecurity(file) &&
		file.File.Owner == uid && file.File.Links == 1 && file.File.Inode != 0 && file.File.Size > 0 &&
		file.File.Mode == unix.S_IFREG|0600
}

// Active images change size and timestamps. Never relax their name,
// device, generation, birth time, owner, mode, ACL, flags or link count.
func sameImage(saved, current Observation) bool {
	if saved.File.Inode == 0 || saved.File.Links != 1 || current.File.Size <= 0 {
		return false
	}
	saved.File.Size, saved.File.Modified, saved.File.Changed = current.File.Size, current.File.Modified, current.File.Changed
	return saved == current
}

type labResources struct {
	permit                           labPermit
	host, work, image, mount, trials Observation
	mountDir                         Observation
	attachment                       diskBinding
	stage                            string
	attached, complete               bool
	roots                            []*Root
}

// A normal detach may remove the mount point. A surviving directory must
// still be the private object that this session created before attachment.
func (r *labResources) ownsMountDir(current Observation) bool {
	return current.Mount == r.work.Mount && labDirectory(current, uint32(r.permit.uid), true) &&
		sameBinding(r.mountDir, current)
}

func (r *labResources) track(root *Root) *Root {
	r.roots = append(r.roots, root)
	return root
}

func (r *labResources) closeRoots() error {
	var result error
	for i := len(r.roots) - 1; i >= 0; i-- {
		root := r.roots[i]
		if !root.anchor.closed && root.Close() != nil {
			result = Unavailable
		}
	}
	r.roots = nil
	return result
}

// Private, salted commitment for reconciliation. Never print names,
// device numbers, UUIDs, untrusted tool output or the authorization token.
func (r *labResources) commitment() [32]byte {
	h := sha256.New()
	fmt.Fprint(h, r.permit.approval)
	for _, o := range []Observation{r.work, r.image} {
		fmt.Fprintf(h, "|%v/%d/%d/%d/%v/%d/%d", o.Mount.Volume, o.File.Device, o.File.Inode, o.File.Generation, o.File.Created, o.File.Owner, o.File.Mode)
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func (r *labResources) reconciled(work, image Observation, info plist) bool {
	return !r.attached && detached(info) && sameBinding(work, r.work) &&
		ownedImage(work, image, uint32(r.permit.uid)) && sameImage(r.image, image)
}

// Returns true only for an operation that may be reviewed for manual
// recovery. The harness never deletes an image or its workspace.
func (r *labResources) reviewable(work, image Observation, info plist, receipt [32]byte) bool {
	return r.complete && receipt == r.commitment() && r.reconciled(work, image, info)
}

type labProof struct {
	permit                     labPermit
	now                        time.Time
	uid                        int
	driver                     string
	work, image, mount, trials Observation
	binding                    diskBinding
}

func (r *labResources) permitsTrial(p labProof) bool {
	k, ok := p.permit.authorize(p.uid, p.now)
	uid := uint32(p.uid)
	return ok && p.permit == r.permit && r.attached && !r.complete &&
		sameBinding(r.work, p.work) && ownedImage(p.work, p.image, uid) && sameImage(r.image, p.image) &&
		p.binding == r.attachment && p.binding.controller != "" && p.binding.registry != "" && p.binding.store != "" && p.binding.leaf != "" &&
		p.binding.volume == p.mount.Mount.Volume && p.driver != "" && p.binding.driver == p.driver &&
		sameBinding(p.mount, r.mount) && isolatedMount(k, uid, r.host, p.mount) && p.trials.Mount == p.mount.Mount &&
		labDirectory(p.trials, uid, true) && sameBinding(p.trials, r.trials)
}
