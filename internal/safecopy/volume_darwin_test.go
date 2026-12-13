//go:build darwin && cgo && safecopy_volume_tests

package safecopy

import (
	"bytes"
	"context"
	"crypto/sha256"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

const (
	hdi       = "/usr/bin/hdiutil"
	diskutil  = "/usr/sbin/diskutil"
	labParent = "/private/tmp"
	imageName = "fixture.dmg"
)

type limitedOutput struct{ buf bytes.Buffer }

func (b *limitedOutput) Write(data []byte) (int, error) {
	if len(data) > maxToolOutput-b.buf.Len() {
		return 0, Truncated
	}
	return b.buf.Write(data)
}

func labTool(t *testing.T, tool string, args ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Env = []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "LC_ALL=C"}
	cmd.WaitDelay = 2 * time.Second
	var output limitedOutput
	cmd.Stdout = &output
	if cmd.Run() != nil || ctx.Err() != nil {
		t.Fatal("tool failure, preserve resources for reconciliation")
	}
	return output.buf.String()
}

func labPlist(t *testing.T, tool string, args ...string) plist {
	t.Helper()
	p, err := readPlist(labTool(t, tool, args...))
	if err != nil {
		t.Fatal("invalid structured tool response")
	}
	return p
}

func labDriver(t *testing.T, k imageKind) string {
	build := strings.TrimSpace(labTool(t, "/usr/bin/sw_vers", "-buildVersion"))
	if build == "" {
		t.Fatal("missing OS build")
	}
	switch k.filesystem {
	case "tuxera_ntfs":
		const bundle = "/Library/Filesystems/tuxera_ntfs.fs/Contents/Info.plist"
		property := func(key string) string {
			return strings.TrimSpace(labTool(t, "/usr/bin/plutil", "-extract", key, "raw", "-o", "-", bundle))
		}
		if !activeTuxera(property("CFBundleIdentifier"), property("CFBundleVersion"), labTool(t, "/usr/sbin/kextstat", "-l", "-b", tuxeraID)) {
			t.Fatal("unverified Tuxera activation")
		}
		return build + "/tuxera_ntfs/2027.0.1/2023.5.23"
	case "apfs", "exfat":
		return build + "/" + k.filesystem
	default:
		t.Fatal("unexpected driver")
	}
	return ""
}

func currentPermit() labPermit {
	expiry, _ := strconv.ParseInt(os.Getenv("CHALCHI_LAB_EXPIRY"), 10, 64)
	return labPermit{os.Getenv("CHALCHI_LAB_KIND"), os.Getenv("CHALCHI_LAB_NONCE"), os.Getenv("CHALCHI_LAB_APPROVAL"), os.Geteuid(), expiry}
}

type imageSession struct {
	labResources
	t                              *testing.T
	k                              imageKind
	driver, base, imagePath, point string
	tmp, workspace, mounted        *Root
	receipt                        plist
}

func (s *imageSession) open(path string) *Root {
	r, err := OpenRoot(path)
	must(s.t, err)
	return s.track(r)
}

func (s *imageSession) info() plist {
	return labPlist(s.t, hdi, "info", "-plist")
}

func (s *imageSession) authorized() bool {
	p := currentPermit()
	k, ok := p.authorize(os.Getuid(), time.Now())
	return ok && p == s.permit && k == s.k && os.Getenv("CI") == "" && s.t.Context().Err() == nil
}

func (s *imageSession) hostCheck() {
	o, err := s.tmp.Revalidate()
	if err != nil || !s.authorized() || !sameBinding(o, s.host) || !labHost(s.tmp.chain, o) ||
		labDriver(s.t, s.k) != s.driver {
		s.t.Fatal("host, approval or driver changed")
	}
}

func (s *imageSession) privateCheck() Observation {
	s.hostCheck()
	o, err := s.workspace.Revalidate()
	if err != nil || !sameBinding(o, s.work) || o.Mount != s.host.Mount || !labDirectory(o, uint32(s.permit.uid), true) {
		s.t.Fatal("laboratory workspace is not isolated")
	}
	return o
}

func (s *imageSession) imageCheck() (Observation, Observation) {
	work := s.privateCheck()
	image, err := s.workspace.Inspect(imageName)
	if err != nil || !ownedImage(work, image, uint32(s.permit.uid)) || !sameImage(s.image, image) {
		s.t.Fatal("backing file identity lost")
	}
	return work, image
}

func (s *imageSession) prepare() {
	s.tmp = s.open(labParent)
	var err error
	s.host, err = s.tmp.Revalidate()
	must(s.t, err)
	if !labHost(s.tmp.chain, s.host) {
		s.t.Fatal("insufficient host isolation")
	}
	s.driver = labDriver(s.t, s.k)
	var fs unix.Statfs_t
	must(s.t, unix.Fstatfs(s.tmp.anchor.fd, &fs))
	if fs.Bsize == 0 || fs.Bavail < (4<<30+uint64(fs.Bsize)-1)/uint64(fs.Bsize) || !detached(s.info()) {
		s.t.Fatal("insufficient space or other image attachments")
	}
	s.hostCheck()
	name := "chalchi-volume-" + s.permit.nonce
	s.stage = "workspace-pending"
	must(s.t, unix.Mkdirat(s.tmp.anchor.fd, name, 0700))
	s.base = labParent + "/" + name
	s.imagePath, s.point = s.base+"/"+imageName, s.base+"/mount"
	s.workspace = s.open(s.base)
	s.work, err = s.workspace.Revalidate()
	must(s.t, err)
	s.privateCheck()
	entries, err := os.ReadDir(s.base)
	must(s.t, err)
	if len(entries) != 0 || !detached(s.info()) {
		s.t.Fatal("workspace not empty or attachment reused")
	}
	s.privateCheck()
	s.stage = "image-pending"
	labTool(s.t, hdi, "create", "-size", "1g", "-format", "UDRW", "-fs", s.k.format, "-volname", "CHALCHILAB", s.imagePath)
	s.image, err = s.workspace.Inspect(imageName)
	must(s.t, err)
	s.imageCheck()
	s.stage = "image-retained"
	s.t.Logf("private image commitment %x", s.commitment())
}

// Inspect the detached namespace before reusing a mount directory. Never
// accept an EEXIST result as evidence that the directory is ours.
func (s *imageSession) detachedPoint() bool {
	s.imageCheck()
	entries, err := os.ReadDir(s.base)
	must(s.t, err)
	found, image := false, false
	for _, e := range entries {
		switch e.Name() {
		case imageName:
			image = true
		case "mount":
			found = true
		default:
			s.t.Fatal("unexpected workspace entry")
		}
	}
	if !image {
		s.t.Fatal("backing file missing")
	}
	if found {
		o, err := s.workspace.Inspect("mount")
		if err != nil || !s.ownsMountDir(o) {
			s.t.Fatal("unresolved mount directory")
		}
		children, err := os.ReadDir(s.point)
		if err != nil || len(children) != 0 {
			s.t.Fatal("unexpected mount directory contents")
		}
	}
	return found
}

func (s *imageSession) attach() {
	s.imageCheck()
	if !detached(s.info()) {
		s.t.Fatal("refusing attachment reuse")
	}
	if !s.detachedPoint() {
		if s.mountDir.directory {
			s.t.Fatal("mount directory disappeared after detachment")
		}
		s.imageCheck()
		s.stage = "mount-directory-pending"
		must(s.t, unix.Mkdirat(s.workspace.anchor.fd, "mount", 0700))
		o, err := s.workspace.Inspect("mount")
		must(s.t, err)
		s.mountDir = o
	}
	if !s.detachedPoint() || !detached(s.info()) {
		s.t.Fatal("occupied mount point or attachment reuse")
	}
	s.imageCheck()
	now, err := s.workspace.Inspect("mount")
	if err != nil || !s.ownsMountDir(now) {
		s.t.Fatal("mount directory changed")
	}
	s.stage = "attachment-uncertain"
	s.attached = true // remains uncertain until positive detachment evidence
	s.receipt = labPlist(s.t, hdi, "attach", "-plist", "-nobrowse", "-owners", "on", "-mountpoint", s.point, s.imagePath)
	s.mounted = s.open(s.point)
	s.attachment = diskBinding{}
	p := s.proof()
	s.attachment = p.binding
	s.mount = p.mount
	s.stage = "attached"
}

// Correlate the live image service, targeted disk topology and held mount.
// Only structured identifiers from the unique, freshly attached image can
// reach diskutil. No global physical device listing is used.
func (s *imageSession) proof() labProof {
	t := s.t
	var p labProof
	p.work, p.image = s.imageCheck()
	mount, err := s.mounted.Revalidate()
	if err != nil || !isolatedMount(s.k, uint32(s.permit.uid), s.host, mount) {
		t.Fatal("mount isolation unavailable")
	}
	var fs unix.Statfs_t
	must(t, unix.Fstatfs(s.mounted.anchor.fd, &fs))
	if unix.ByteSliceToString(fs.Mntonname[:]) != s.point {
		t.Fatal("wrong mount point")
	}
	q := diskQueries{
		info: func(path string) plist { return labPlist(t, diskutil, "info", "-plist", path) },
		apfs: func(id string) plist { return labPlist(t, diskutil, "apfs", "list", "-plist", id) },
	}
	b, ok := bindDisk(s.k, s.receipt, s.info(), s.imagePath, s.point, unix.ByteSliceToString(fs.Mntfromname[:]), mount.Mount, s.driver, q)
	if !ok || (s.attachment != (diskBinding{}) && s.attachment != b) {
		t.Fatal("ambiguous image, controller, partition, volume or driver")
	}
	// Tool calls may block. Check names and borrowed identities again.
	p.work, p.image = s.imageCheck()
	p.mount, err = s.mounted.Revalidate()
	if err != nil || !sameBinding(mount, p.mount) || !s.authorized() {
		t.Fatal("binding changed during verification")
	}
	p.now, p.uid, p.permit, p.driver, p.binding = time.Now(), os.Getuid(), currentPermit(), s.driver, b
	return p
}

func (s *imageSession) detach() {
	s.stage = "detach-pending"
	p := s.proof()
	trials, err := s.mounted.Inspect("trials")
	must(s.t, err)
	p.trials = trials
	p.now = time.Now()
	if !s.authorized() || !s.permitsTrial(p) {
		s.t.Fatal("detachment isolation lost")
	}
	must(s.t, s.mounted.Close())
	s.stage = "detach-uncertain"
	labTool(s.t, hdi, "detach", s.point)
	work, image := s.imageCheck()
	info := s.info()
	if !detached(info) {
		s.t.Fatal("attachment still present")
	}
	if !s.detachedPoint() {
		s.mountDir = Observation{}
	}
	s.attached = false
	if !s.reconciled(work, image, info) {
		s.t.Fatal("detachment not established")
	}
	s.stage = "detached-retained"
}

type trialEvidence struct {
	volume   MountIdentity
	caps     VolumeCapabilities
	identity FileIdentity
	winning  map[PublicationStrategy][]contest
	canaries []sidecars
}

func (s *imageSession) runTrials(e *trialEvidence, first bool) {
	t := s.t
	proof := s.proof()
	if first {
		e.volume, e.caps = proof.mount.Mount, proof.mount.Capabilities
		if !s.authorized() || proof.binding != s.attachment || !sameBinding(proof.mount, s.mount) {
			t.Fatal("trial creation denied")
		}
		s.stage = "trials-pending"
		must(t, unix.Mkdirat(s.mounted.anchor.fd, "trials", 0700))
	} else {
		m := proof.mount.Mount
		// Device and FSID may legitimately change on a new attachment.
		m.Device, m.FSID = e.volume.Device, e.volume.FSID
		if m != e.volume || proof.mount.Capabilities != e.caps {
			t.Fatal("remount profile changed")
		}
	}
	w, err := s.mounted.openRelative("trials")
	must(t, err)
	defer w.close()
	s.trials, err = w.revalidate()
	must(t, err)
	if first {
		e.identity = s.trials.File
	} else {
		f := s.trials.File
		f.Device = e.identity.Device
		if !e.identity.sameDirectory(f) {
			t.Fatal("trial directory replaced across remount")
		}
	}
	d := trialDir{w.entries[0].fd, func() bool {
		p := s.proof()
		var err error
		p.trials, err = w.revalidate()
		p.now = time.Now()
		return err == nil && s.authorized() && s.permitsTrial(p)
	}}
	if !d.check() {
		t.Fatal("insufficient effective trial isolation")
	}
	s.stage = "trials-retained"
	if !first {
		if readFixture(t, d.fd, "ownership").digest != sha256.Sum256([]byte(s.permit.nonce)) {
			t.Fatal("invalid remount marker")
		}
		for strategy, rounds := range e.winning {
			prefix := string(strategy)
			if readFixture(t, d.fd, prefix+"-original").digest != sha256.Sum256([]byte("keep")) ||
				readFixture(t, d.fd, prefix+"-candidate").digest != sha256.Sum256([]byte("candidate")) {
				t.Fatal("conflict changed on remount")
			}
			for _, c := range rounds {
				now := readFixture(t, d.fd, c.final)
				now.id.Device = c.winner.observed.id.Device
				if now != c.winner.observed {
					t.Fatal("remounted winner mismatch")
				}
				if now.id.Links == 2 && readFixture(t, d.fd, c.winner.name) != readFixture(t, d.fd, c.final) {
					t.Fatal("interrupted link lost")
				}
			}
		}
		for _, files := range e.canaries {
			files.verify(t, d.fd, true)
		}
		return
	}
	d.create(t, "ownership", s.permit.nonce)
	// Unknown production declarations do not veto a confined experiment.
	var strategies []PublicationStrategy
	if e.caps.RenameExclusive != Unsupported {
		strategies = append(strategies, RenameExclusive)
	}
	if e.caps.HardLinks != Unsupported {
		strategies = append(strategies, Link)
	}
	if len(strategies) == 0 {
		t.Fatal("no available primitive")
	}
	e.canaries = []sidecars{
		sidecarTrials(t, d, "aged-", strategies, func() { time.Sleep(185 * time.Second) }),
		sidecarTrials(t, d, "new-", strategies, nil),
	}
	e.winning = make(map[PublicationStrategy][]contest)
	for _, strategy := range strategies {
		e.winning[strategy] = publicationTrials(t, d, strategy)
		t.Logf("%s passed %d private contests", strategy, len(e.winning[strategy]))
	}
	if !d.check() {
		t.Fatal("trial isolation lost")
	}
}

func TestDisposableVolume(t *testing.T) {
	permit := currentPermit()
	k, ok := permit.authorize(os.Getuid(), time.Now())
	if !ok || os.Getenv("CI") != "" {
		t.Fatal("laboratory authorization missing or invalid")
	}
	s := &imageSession{t: t, k: k, labResources: labResources{permit: permit, stage: "preflight"}}
	t.Cleanup(func() {
		if s.closeRoots() != nil {
			t.Error("descriptor close failed")
		}
		if t.Failed() {
			s.complete = false
		}
		t.Logf("stage=%s attachment_unresolved=%t complete=%t private_commitment=%x", s.stage, s.attached, s.complete, s.commitment())
	})
	s.prepare()
	originalReceipt := s.commitment()
	var evidence trialEvidence
	for pass := range 2 {
		s.attach()
		s.runTrials(&evidence, pass == 0)
		s.detach()
	}
	if s.detachedPoint() != s.mountDir.directory {
		t.Fatal("detached workspace changed")
	}
	work, image := s.imageCheck()
	info := s.info()
	s.complete = true
	if !s.reviewable(work, image, info, originalReceipt) {
		s.complete = false
		t.Fatal("manual review evidence incomplete")
	}
}
