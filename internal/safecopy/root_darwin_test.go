package safecopy

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func fixture(t *testing.T) string {
	t.Helper()
	path, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal("resolve test directory")
	}
	must(t, os.Chmod(path, 0700))
	return path
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("fixture operation failed (%T)", err)
	}
}

func openFixture(t *testing.T, path string) *Root {
	t.Helper()
	r, err := OpenRoot(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { must(t, r.Close()) })
	return r
}

func TestRelativeInspection(t *testing.T) {
	base := fixture(t)
	dir := filepath.Join(base, "sub")
	must(t, os.Mkdir(dir, 0700))
	file := filepath.Join(dir, "item")
	must(t, os.WriteFile(file, []byte("first"), 0600))
	r := openFixture(t, base)
	top, err := r.Revalidate()
	must(t, err)
	sub, err := r.Inspect("sub")
	must(t, err)
	first, err := r.Inspect("sub/item")
	must(t, err)
	if first.File.Inode == 0 || first.File.Size != 5 || first.Mount != top.Mount || sub.File.sameDirectory(top.File) {
		t.Fatal("identity mismatch")
	}
	must(t, os.WriteFile(file, []byte("change"), 0600))
	second, err := r.Inspect("sub/item")
	must(t, err)
	if sameEntry(first.File, second.File) {
		t.Fatal("content change signal lost")
	}
	must(t, os.Rename(dir, dir+"-old"))
	must(t, os.Mkdir(dir, 0700))
	must(t, os.WriteFile(file, []byte("first"), 0600))
	replaced, err := r.Inspect("sub/item")
	must(t, err)
	newDir, err := r.Inspect("sub")
	must(t, err)
	if sameEntry(first.File, replaced.File) || sameBinding(sub, newDir) {
		t.Fatal("replacement missed")
	}
}

func TestReplacedRootAndAncestor(t *testing.T) {
	for _, ancestor := range []bool{true, false} {
		base := fixture(t)
		path := filepath.Join(base, "parent", "root")
		must(t, os.MkdirAll(path, 0700))
		r := openFixture(t, path)
		if ancestor {
			must(t, os.Rename(base+"/parent", base+"/moved"))
			must(t, os.Mkdir(base+"/parent", 0700))
			// Rebind the very same root inode through a different parent.
			must(t, os.Rename(base+"/moved/root", path))
		} else {
			must(t, os.Rename(path, path+"-moved"))
			must(t, os.Mkdir(path, 0700))
		}
		if _, err := r.Revalidate(); err != Changed {
			t.Fatal("stale root accepted")
		}
		if _, err := r.Inspect("entry"); err != Changed {
			t.Fatal("stale walk accepted")
		}
	}
}

func TestRejectedPathsAndTrust(t *testing.T) {
	base := fixture(t)
	must(t, os.Mkdir(base+"/dir", 0700))
	must(t, os.Symlink("dir", base+"/linked"))
	must(t, os.Symlink("absent", base+"/dangling"))
	must(t, unix.Mkfifo(base+"/pipe", 0600))
	for _, path := range []string{"", "/", "relative", base + "/../dir", base + "/linked", base + "/linked/dir"} {
		if r, err := OpenRoot(path); err == nil {
			r.Close()
			t.Fatal("unsafe root accepted")
		}
	}
	r := openFixture(t, base)
	for _, p := range []string{"", ".", "..", "/dir", "dir/", "dir//file", "dir/../dir", "dir\x00", "linked", "linked/child", "dangling", "pipe"} {
		if _, err := r.Inspect(p); err != InvalidPath {
			t.Fatalf("unexpected path result %v", err)
		}
	}
	must(t, os.Chmod(base+"/dir", 0777))
	o, err := r.Inspect("dir")
	must(t, err)
	if o.Trust != Untrusted {
		t.Fatalf("shared directory %v", o.Trust)
	}
	must(t, os.Chmod(base, 0755))
	if _, err := r.Revalidate(); err != Changed {
		t.Fatal("mode change missed")
	}
}

func TestTrustPolicy(t *testing.T) {
	o := Observation{File: FileIdentity{Owner: 501, Mode: unix.S_IFDIR | 0700},
		Mount:        MountIdentity{Filesystem: "test", Device: 1, FSID: [2]int32{1}, Volume: [16]byte{1}, Flags: unix.MNT_LOCAL},
		Capabilities: VolumeCapabilities{NoPermissions: Unsupported, ExtendedSecurity: Declared}}
	check := func(x Observation, access bool, acl, want Reason) {
		t.Helper()
		x.ACL.State = map[Reason]ACLState{"": ACLAbsent, Untrusted: ACLPresent, Unavailable: ACLUnavailable}[acl]
		if got := directoryTrust(x, 501, true, access); got != want {
			t.Fatalf("trust %q, want %q", got, want)
		}
	}
	check(o, true, "", "")
	check(o, false, "", Untrusted)
	check(o, true, Untrusted, Untrusted)
	check(o, true, Unavailable, Unavailable)
	for _, flags := range []uint32{0, unix.MNT_LOCAL | unix.MNT_IGNORE_OWNERSHIP, unix.MNT_LOCAL | unix.MNT_RDONLY, unix.MNT_LOCAL | unix.MNT_UNION} {
		x := o
		x.Mount.Flags = flags
		check(x, true, "", Incompatible)
	}
	x := o
	x.File.Owner++
	check(x, true, "", Untrusted)
	x = o
	x.File.Mode = unix.S_IFDIR | 0500
	check(x, true, "", Untrusted)
	x = o
	x.Capabilities.NoPermissions = Declared
	check(x, true, "", Incompatible)
	x = o
	x.Mount.Volume = [16]byte{}
	check(x, true, "", Unavailable)
}

func TestClosedRoot(t *testing.T) {
	r, err := OpenRoot(fixture(t))
	must(t, err)
	alias := *r
	must(t, r.Close())
	if _, err = alias.Revalidate(); err != Unavailable || alias.Close() != Unavailable {
		t.Fatal("stale descriptor usable")
	}
}

func TestRelocatedRelativeChain(t *testing.T) {
	for _, kind := range []string{"move", "replace", "same-leaf", "symlink"} {
		t.Run(kind, func(t *testing.T) {
			path := fixture(t)
			must(t, os.MkdirAll(path+"/a/b", 0700))
			must(t, os.WriteFile(path+"/a/b/file", []byte("x"), 0600))
			r := openFixture(t, path)
			w, err := r.openRelative("a/b/file")
			must(t, err)
			defer w.close()
			if _, err = w.revalidate(); err != nil {
				t.Fatal(err)
			}
			must(t, os.Rename(path+"/a", path+"/moved"))
			switch kind {
			case "replace":
				must(t, os.MkdirAll(path+"/a/b", 0700))
				must(t, os.WriteFile(path+"/a/b/file", []byte("x"), 0600))
			case "same-leaf":
				must(t, os.Mkdir(path+"/a", 0700))
				must(t, os.Rename(path+"/moved/b", path+"/a/b"))
			case "symlink":
				must(t, os.Symlink("moved", path+"/a"))
			}
			if _, err = r.Revalidate(); err != nil {
				t.Fatal("root should be unchanged")
			}
			if _, err = w.revalidate(); err != Changed {
				t.Fatal("relative replacement missed")
			}
			fds := append([]relativeEntry(nil), w.entries...)
			w.close()
			for _, e := range fds {
				var st unix.Stat_t
				if unix.Fstat(e.fd, &st) != unix.EBADF {
					t.Fatal("relative fd leaked")
				}
			}
		})
	}
}

func TestRootRoleAndStickyMode(t *testing.T) {
	p, r, _ := scenario()
	m := p.current.Mount
	other := m
	other.FSID[0]++
	if classifyRoot(m, m) != SubdirectoryRoot || classifyRoot(m, other) != VolumeRoot || classifyRoot(MountIdentity{}, m) != ObservationOnly {
		t.Fatal("root classification")
	}
	for _, role := range []RootKind{ObservationOnly, VolumeRoot} {
		p.approved.RootKind, p.current.RootKind = role, role
		if got := selectStrategy(p, []ValidationEvidence{r}); got.Reason != InvalidPath || got.Strategy != "" {
			t.Fatal("observable root accepted")
		}
	}
	o := p.current
	o.Mount.Flags = unix.MNT_LOCAL
	o.File.Mode = unix.S_IFDIR | unix.S_ISVTX | 0777
	if directoryTrust(o, 501, false, true) != Untrusted {
		t.Fatal("sticky parent alone trusted")
	}
}
