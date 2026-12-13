package safecopy

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func syntheticSession() (labResources, labProof) {
	now := time.Unix(1000, 0)
	p := labPermit{kind: "APFS", nonce: strings.Repeat("a", 32), uid: 501, expiry: 1100}
	p.approval = fmt.Sprintf("ISOLATED-V2-501-APFS-%s-1100", p.nonce)
	work := Observation{directory: true, Access: true, ACL: ACLResult{State: ACLAbsent},
		File:         FileIdentity{Device: 1, Inode: 2, Owner: 501, Mode: unix.S_IFDIR | 0700, Links: 1},
		Mount:        MountIdentity{Filesystem: "apfs", Device: 1, FSID: [2]int32{1}, Volume: [16]byte{1}, Flags: unix.MNT_LOCAL},
		Capabilities: VolumeCapabilities{ExtendedSecurity: Declared, NoPermissions: Unsupported, CaseSensitive: Unsupported}}
	host := work
	host.File.Owner, host.File.Mode, host.File.Inode = 0, unix.S_IFDIR|01777, 1
	image := work
	image.directory = false
	image.File.Mode, image.File.Size, image.File.Inode = unix.S_IFREG|0600, 1024, 3
	mount := work
	mount.RootKind = VolumeRoot
	mount.Mount.Device, mount.Mount.FSID[0], mount.Mount.Volume[0], mount.File.Device = 2, 2, 2, 2
	trials := mount
	trials.RootKind = ObservationOnly
	trials.File.Inode = 4
	b := diskBinding{controller: "disk91", registry: "virtual", store: "disk91s2", container: "disk92", leaf: "disk92s1", driver: "synthetic/apfs", volume: mount.Mount.Volume}
	return labResources{permit: p, host: host, work: work, image: image, mount: mount, trials: trials, attachment: b, attached: true},
		labProof{permit: p, now: now, uid: 501, driver: b.driver, work: work, image: image, mount: mount, trials: trials, binding: b}
}

func TestLaboratoryGate(t *testing.T) {
	r, p := syntheticSession()
	if !r.permitsTrial(p) || p.mount.Capabilities.RenameExclusive != Unknown {
		t.Fatal("confined unknown publication profile blocked")
	}
	for name, change := range map[string]func(*labProof){
		"absent approval":    func(p *labProof) { p.permit.approval = "" },
		"wrong case":         func(p *labProof) { p.permit.kind = "APFSX" },
		"raw path":           func(p *labProof) { p.permit.nonce = ".." },
		"root":               func(p *labProof) { p.uid = 0 },
		"expired after wait": func(p *labProof) { p.now = p.now.Add(185 * time.Second) },
		"work replaced":      func(p *labProof) { p.work.File.Inode++ },
		"missing ownership":  func(p *labProof) { p.image.File.Owner++ },
		"image replaced":     func(p *labProof) { p.image.File.Created[0]++ },
		"image linked":       func(p *labProof) { p.image.File.Links++ },
		"reused BSD":         func(p *labProof) { p.binding.registry = "other" },
		"controller":         func(p *labProof) { p.binding.controller = "" },
		"store":              func(p *labProof) { p.binding.store = "other" },
		"driver":             func(p *labProof) { p.driver = "" },
		"volume":             func(p *labProof) { p.mount.Mount.Volume[0]++ },
		"lost mount":         func(p *labProof) { p.mount.Mount = p.work.Mount },
		"external":           func(p *labProof) { p.mount.Mount.Flags |= unix.MNT_REMOVABLE },
		"ignored":            func(p *labProof) { p.mount.Mount.Flags |= unix.MNT_IGNORE_OWNERSHIP },
		"synthetic":          func(p *labProof) { p.mount.Capabilities.NoPermissions = Declared },
		"ACL omitted":        func(p *labProof) { p.trials.ACL.State = ACLOmitted },
		"ACL inherited":      func(p *labProof) { p.trials.ACL = ACLResult{State: ACLPresent, Inherited: true, MutationGrant: true} },
		"directory moved":    func(p *labProof) { p.trials.File.Inode++ },
		"mode":               func(p *labProof) { p.trials.File.Mode |= 0020 },
		"denied":             func(p *labProof) { p.trials.Access = false },
	} {
		t.Run(name, func(t *testing.T) {
			x := p
			change(&x)
			calls := 0
			d := trialDir{fd: 1, check: func() bool { return r.permitsTrial(x) }}
			if err := d.mutate(func(int) error { calls++; return nil }); err != Untrusted || calls != 0 {
				t.Fatal("mutation reached")
			}
		})
	}
	// Matching snapshots alone cannot cure an initially unsafe directory.
	for _, state := range []ACLState{ACLOmitted, ACLUnavailable, ACLMalformed, ACLEmpty, ACLPresent} {
		p.trials.ACL.State = state
		r.trials = p.trials
		if r.permitsTrial(p) {
			t.Fatal("unsafe initial ACL accepted")
		}
	}
	parent := r.host
	parent.File.Mode = unix.S_IFDIR | 0755
	chain := []Observation{parent, parent, r.host}
	if !labHost(chain, r.host) {
		t.Fatal("synthetic host")
	}
	chain[1].ACL.State = ACLOmitted
	if labHost(chain, r.host) {
		t.Fatal("sticky alone accepted")
	}
}

func TestLaboratoryReconciliation(t *testing.T) {
	r, p := syntheticSession()
	dirBeforeAttach := p.work
	dirBeforeAttach.File.Inode = 19
	if r.ownsMountDir(dirBeforeAttach) {
		t.Fatal("untracked mount directory")
	}
	r.mountDir = dirBeforeAttach
	if !r.ownsMountDir(dirBeforeAttach) {
		t.Fatal("lost original mount directory")
	}
	replaced := dirBeforeAttach
	replaced.File.Inode++
	if r.ownsMountDir(replaced) || r.ownsMountDir(p.trials) {
		t.Fatal("replaced or still mounted directory")
	}
	receipt := r.commitment()
	empty := plist{"images": []any{}}
	if r.reviewable(p.work, p.image, empty, receipt) {
		t.Fatal("active image")
	}
	r.attached = false
	if r.reviewable(p.work, p.image, empty, receipt) {
		t.Fatal("aborted operation")
	}
	r.complete = true
	if !r.reviewable(p.work, p.image, empty, receipt) {
		t.Fatal("positive reconciliation")
	}
	for _, info := range []plist{nil, {"images": "none"}, {"images": []any{plist{}}}} {
		if r.reviewable(p.work, p.image, info, receipt) {
			t.Fatal("missing detach evidence")
		}
	}
	if r.reviewable(p.work, p.image, empty, [32]byte{}) {
		t.Fatal("missing receipt")
	}
	work := p.work
	work.File.Inode++
	if r.reviewable(work, p.image, empty, receipt) {
		t.Fatal("wrong parent")
	}
	p.image.File.Generation++
	if r.reviewable(p.work, p.image, empty, receipt) {
		t.Fatal("replaced image")
	}
	// A real private regular file and parent, without a disk image.
	dir := fixture(t)
	a, err := OpenRoot(dir)
	must(t, err)
	r.track(a)
	defer r.closeRoots()
	must(t, os.WriteFile(dir+"/owned", []byte("private"), 0600))
	original, err := a.Inspect("owned")
	must(t, err)
	must(t, os.Rename(dir+"/owned", dir+"/moved"))
	must(t, os.WriteFile(dir+"/owned", []byte("private"), 0600))
	replacement, err := a.Inspect("owned")
	must(t, err)
	if sameImage(original, replacement) {
		t.Fatal("identical contents hid a replaced resource")
	}
	b, err := OpenRoot(dir)
	must(t, err)
	r.track(b)
	must(t, a.Close())
	must(t, r.closeRoots())
	must(t, r.closeRoots())
	if _, err = b.Revalidate(); err != Unavailable {
		t.Fatal("abort leaked handle")
	}
}

func TestTuxeraEvidence(t *testing.T) {
	const bundle = "com.tuxera.filesystems.util.tuxera_ntfs"
	row := "index " + tuxeraID + " (2023.5.23)"
	if !activeTuxera(bundle, "2027.0.1", row) {
		t.Fatal("positive driver metadata")
	}
	for _, text := range []string{"", row + "\n" + row, "other (2023.5.23)", tuxeraID + " (different)", row + "junk"} {
		if activeTuxera(bundle, "2027.0.1", text) {
			t.Fatal("ambiguous driver accepted")
		}
	}
}

func TestToolPlist(t *testing.T) {
	const body = "<key>images</key><array><dict><key>image-path</key><string>test</string></dict></array>"
	raw := "<plist><dict>" + body + "</dict></plist>"
	p, err := readPlist(raw)
	if err != nil || p.one("images").str("image-path") != "test" {
		t.Fatal("valid plist")
	}
	for _, bad := range []string{"device\tlabel\tpath", raw + raw, raw[:len(raw)-1], strings.Repeat("a", maxToolOutput+1),
		"<plist><dict>" + body + body + "</dict></plist>", "<plist><dict><key>x</key><true>text</true></dict></plist>"} {
		if _, err = readPlist(bad); err == nil {
			t.Fatal("malformed receipt")
		}
	}
}

func TestSynthesizedVolumeBinding(t *testing.T) {
	_, p := syntheticSession()
	k, _ := p.permit.authorize(p.uid, p.now)
	const image, point, uuid = "fresh", "private", "02000000-0000-0000-0000-000000000000"
	entities := func() []any {
		return []any{
			plist{"dev-entry": "/dev/disk91"}, plist{"dev-entry": "/dev/disk91s2"}, plist{"dev-entry": "/dev/disk92"},
			plist{"dev-entry": "/dev/disk92s1", "mount-point": point},
		}
	}
	receipt := plist{"system-entities": entities()}
	live := plist{"image-path": image, "system-entities": entities()}
	info := plist{"images": []any{live}}
	controller := plist{"DeviceIdentifier": "disk91", "DeviceNode": "/dev/disk91", "VirtualOrPhysical": "Virtual", "Whole": true, "DeviceTreePath": "virtual", "BusProtocol": "Disk Image"}
	store := plist{"DeviceIdentifier": "disk91s2", "DeviceNode": "/dev/disk91s2", "VirtualOrPhysical": "Virtual", "Whole": false, "ParentWholeDisk": "disk91"}
	vol := plist{"DeviceIdentifier": "disk92s1", "DeviceNode": "/dev/disk92s1", "VirtualOrPhysical": "Virtual", "Whole": false, "MountPoint": point, "VolumeUUID": uuid,
		"APFSContainerReference": "disk92", "ParentWholeDisk": "disk92", "FilesystemType": "apfs", "TypeBundle": "apfs", "WritableVolume": true}
	container := plist{"ContainerReference": "disk92", "Volumes": []any{plist{"DeviceIdentifier": "disk92s1", "APFSVolumeUUID": uuid}},
		"PhysicalStores": []any{plist{"DeviceIdentifier": "disk91s2"}}}
	q := diskQueries{info: func(path string) plist {
		return map[string]plist{point: vol, "/dev/disk91": controller, "/dev/disk91s2": store}[path]
	}, apfs: func(id string) plist {
		if id != "disk92" {
			t.Fatal("unbound APFS query")
		}
		return plist{"Containers": []any{container}}
	}}
	check := func() bool {
		b, ok := bindDisk(k, receipt, info, image, point, "/dev/disk92s1", p.mount.Mount, p.driver, q)
		if ok && b != p.binding {
			t.Fatal("unverified binding accepted")
		}
		return ok
	}
	if !check() {
		t.Fatal("positive APFS topology")
	}
	for _, tc := range []struct {
		dict  plist
		key   string
		value any
	}{
		{info, "images", []any{live, live}}, {live, "image-path", "other"}, {live, "system-entities", []any{}},
		{receipt, "system-entities", append(entities(), plist{"dev-entry": "/dev/disk91"})},
		{controller, "VirtualOrPhysical", "Physical"}, {controller, "BusProtocol", "USB"}, {controller, "DeviceTreePath", ""},
		{vol, "MountPoint", "elsewhere"}, {vol, "TypeBundle", "ntfs"}, {vol, "VolumeUUID", ""},
		{vol, "Whole", true}, {vol, "VolumeUUID", "-" + uuid},
		{store, "ParentWholeDisk", "disk17"}, {container, "PhysicalStores", []any{plist{}, plist{}}},
		{container, "Volumes", []any{}},
	} {
		old := tc.dict[tc.key]
		tc.dict[tc.key] = tc.value
		if check() {
			t.Fatalf("invalid %s accepted", tc.key)
		}
		tc.dict[tc.key] = old
	}
}

func TestDriverBoundVolume(t *testing.T) {
	_, p := syntheticSession()
	k := imageKind{"Tuxera NTFS", "tuxera_ntfs", Unknown}
	vol := p.mount.Mount
	vol.Filesystem = k.filesystem
	const point = "testpoint"
	const source = "/dev/disk91s2"
	entities := []any{plist{"dev-entry": "/dev/disk91"}, plist{"dev-entry": source, "mount-point": point}}
	info := plist{"images": []any{plist{"image-path": "fresh", "system-entities": entities}}}
	receipt := plist{"system-entities": entities}
	raw := plist{"DeviceIdentifier": "disk91s2", "DeviceNode": source, "MountPoint": point, "ParentWholeDisk": "disk91", "Whole": false,
		"VolumeUUID": "02000000-0000-0000-0000-000000000000", "VirtualOrPhysical": "Virtual", "WritableVolume": true,
		"FilesystemType": "tuxera_ntfs", "TypeBundle": "tuxera_ntfs"}
	q := diskQueries{info: func(path string) plist {
		if path == point || path == source {
			return raw
		}
		if path != "/dev/disk91" {
			t.Fatal("unrelated device query")
		}
		return plist{"DeviceNode": path, "DeviceIdentifier": "disk91", "VirtualOrPhysical": "Virtual", "DeviceTreePath": "test", "Whole": true, "BusProtocol": "Disk Image"}
	}}
	check := func(driver string) bool {
		_, ok := bindDisk(k, receipt, info, "fresh", point, source, vol, driver, q)
		return ok
	}
	if !check("known") || check("") {
		t.Fatal("driver requirement")
	}
	query := q.info
	q.info = func(path string) plist {
		if path == source {
			return plist{"DeviceIdentifier": "disk91s2", "DeviceNode": source, "VirtualOrPhysical": "Virtual",
				"Whole": false, "ParentWholeDisk": "disk91", "TypeBundle": "ntfs"}
		}
		return query(path)
	}
	if check("known") {
		t.Fatal("contradictory device report")
	}
	q.info = query
	raw["TypeBundle"] = "ntfs"
	if check("known") {
		t.Fatal("substitute NTFS driver")
	}
}

func TestRecheckAfterWait(t *testing.T) {
	r, p := syntheticSession()
	calls := 0
	op := func(int) error { calls++; return nil }
	d := trialDir{fd: 1, check: func() bool { return r.permitsTrial(p) }}
	must(t, d.mutate(op))
	p.now = p.now.Add(185 * time.Second)
	if d.mutate(op) != Untrusted || calls != 1 {
		t.Fatal("expired wait reused an old approval")
	}
}
