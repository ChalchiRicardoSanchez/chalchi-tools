package safecopy

import "testing"

func scenario() (preflight, ValidationEvidence, ValidationEvidence) {
	m := MountIdentity{Filesystem: "test", Subtype: 2, Flags: 3, ExtendedFlags: 4, Device: 5, FSID: [2]int32{6}, Volume: [16]byte{7}}
	c := VolumeCapabilities{RenameExclusive: Declared, HardLinks: Declared, CaseSensitive: Unsupported,
		CasePreserving: Declared, ExtendedAttributes: Declared, ExtendedSecurity: Declared, NoPermissions: Unsupported}
	target := profile{filesystem: m.Filesystem, subtype: m.Subtype, flags: m.Flags, extendedFlags: m.ExtendedFlags,
		driver: "test-only", driverBuild: "1", osBuild: "test-os", architecture: "test-arch",
		options: "synthetic", securityPolicy: "test-private", capabilities: c}
	o := Observation{directory: true, RootKind: SubdirectoryRoot, ACL: ACLResult{State: ACLAbsent}, File: FileIdentity{Inode: 1}, Mount: m, Capabilities: c}
	p := preflight{approved: o, current: o, target: target}
	return p, ValidationEvidence{target, RenameExclusive, Validated, "synthetic-review"},
		ValidationEvidence{target, Link, Validated, "synthetic-review"}
}

func TestSelection(t *testing.T) {
	p, r, l := scenario()
	check := func(state CapabilityState, strategy PublicationStrategy, evidence ...ValidationEvidence) {
		t.Helper()
		got := selectStrategy(p, evidence)
		if got.State != state || got.Strategy != strategy || (got.Reason == "") != (state == Validated) {
			t.Fatalf("got %+v, want %s %s", got, state, strategy)
		}
	}
	check(Declared, "")
	check(Validated, Link, l)
	check(Validated, RenameExclusive, l, r)
	check(Validated, RenameExclusive, r, l)
	bad := l
	bad.state = Unsafe
	check(Unsafe, "", l, bad, r)
	check(Unsafe, "", r, bad, l)
	bad = l
	bad.review = ""
	check(Unsafe, "", bad)
	p.locked = Link
	check(Validated, Link, r, l)
	check(Unsafe, "", r)
	p.locked = RenameExclusive
	check(Unsafe, "", l)
	p.uncertain = true
	check(Unsafe, "", r, l)
	p.locked = ""
	check(Unsafe, "", l)
	p.uncertain = false
	p.current.Capabilities.RenameExclusive = Unsupported
	p.current.Capabilities.HardLinks = Unsupported
	p.target.capabilities = p.current.Capabilities
	p.approved = p.current
	check(Unsupported, "", r, l)
	p.current.Capabilities.RenameExclusive = Unknown
	p.target.capabilities = p.current.Capabilities
	p.approved = p.current
	check(Unknown, "", r, l)
	p.current.Capabilities.RenameExclusive = Validated
	p.target.capabilities = p.current.Capabilities
	p.approved = p.current
	check(Unsafe, "")
}

func TestProfileBinding(t *testing.T) {
	p, r, _ := scenario()
	for _, change := range []func(*profile){
		func(x *profile) { x.filesystem = "other" }, func(x *profile) { x.subtype++ },
		func(x *profile) { x.driver = "other" }, func(x *profile) { x.driverBuild = "2" },
		func(x *profile) { x.osBuild = "other" }, func(x *profile) { x.architecture = "other" },
		func(x *profile) { x.flags++ }, func(x *profile) { x.extendedFlags++ },
		func(x *profile) { x.options = "changed" }, func(x *profile) { x.securityPolicy = "changed" },
		func(x *profile) { x.capabilities.CaseSensitive = Declared },
	} {
		record := r
		change(&record.target)
		if got := selectStrategy(p, []ValidationEvidence{record}); got.State != Declared || got.Strategy != "" {
			t.Fatal("stale evidence used")
		}
	}
	for _, change := range []func(*preflight){
		func(x *preflight) { x.current.File.Inode++ }, func(x *preflight) { x.current.directory = false },
		func(x *preflight) { x.current.Mount.Device++ }, func(x *preflight) { x.current.Mount.Volume[0]++ },
		func(x *preflight) { x.current.Mount.FSID[0]++ }, func(x *preflight) { x.current.Mount.Flags++ },
		func(x *preflight) { x.current.Mount.ExtendedFlags++ }, func(x *preflight) { x.current.Trust = Untrusted },
		func(x *preflight) { x.current.Trust = Unavailable }, func(x *preflight) { x.current.Trust = NotSupported },
		func(x *preflight) { x.target.driverBuild = "" }, func(x *preflight) { x.target.options = "" },
		func(x *preflight) { x.current.Capabilities.NoPermissions = Declared },
		func(x *preflight) { x.current.Capabilities.CaseSensitive = Unknown },
	} {
		x := p
		change(&x)
		x.target.capabilities = x.current.Capabilities
		x.approved.Trust = x.current.Trust
		x.approved.Capabilities = x.current.Capabilities
		record := r
		record.target = x.target
		if got := selectStrategy(x, []ValidationEvidence{record}); got.Strategy != "" || got.State == Validated {
			t.Fatal("unverified target accepted")
		}
	}
}
