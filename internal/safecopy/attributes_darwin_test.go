//go:build darwin && cgo

package safecopy

import (
	"os"
	"os/exec"
	"testing"

	"golang.org/x/sys/unix"
)

func TestBorrowedDescriptor(t *testing.T) {
	f, err := os.Open(fixture(t))
	must(t, err)
	defer f.Close()
	fd := int(f.Fd())
	var fs unix.Statfs_t
	must(t, unix.Fstatfs(fd, &fs))
	id, caps := readVolume(fd)
	if unix.ByteSliceToString(fs.Fstypename[:]) == "apfs" {
		if id == [16]byte{} || caps.CaseSensitive == Unknown || caps.CasePreserving != Declared || caps.HardLinks != Declared {
			t.Fatal("missing native APFS attributes")
		}
	}
	if id, caps := readVolume(-1); id != [16]byte{} || caps != (VolumeCapabilities{}) || readACL(-1).State != ACLUnavailable {
		t.Fatal("invalid descriptor accepted")
	}
	if _, err = f.Stat(); err != nil {
		t.Error("borrowed descriptor closed")
	}
}

func TestNativeACL(t *testing.T) {
	path := fixture(t)
	f, err := os.Open(path)
	must(t, err)
	defer f.Close()
	fd := int(f.Fd())
	_, c := readVolume(fd)
	var fs unix.Statfs_t
	must(t, unix.Fstatfs(fd, &fs))
	if unix.ByteSliceToString(fs.Fstypename[:]) != "apfs" {
		t.Skip("requires private APFS fixture")
	}
	if c.ExtendedSecurity != Declared {
		t.Fatal("missing ACL capability")
	}
	a := readACL(fd)
	if a.State != ACLOmitted && a.State != ACLAbsent || a.State == ACLOmitted && a.trust() == "" {
		t.Fatal("unexpected initial ACL")
	}
	t.Logf("private APFS attribute omitted: %t", a.State == ACLOmitted)
	// A deny-only fixture exercises inheritance without granting anyone access.
	must(t, exec.Command("/bin/chmod", "+a", "everyone deny writeextattr,directory_inherit", path).Run())
	if a = readACL(fd); a.State != ACLPresent || !a.Deny || !a.Inheritable || a.MutationGrant || a.trust() != Untrusted {
		t.Fatal("native deny ACL")
	}
	must(t, os.Mkdir(path+"/child", 0700))
	child, err := os.Open(path + "/child")
	must(t, err)
	defer child.Close()
	if a = readACL(int(child.Fd())); a.State != ACLPresent || !a.Inherited || !a.Deny || a.trust() != Untrusted {
		t.Fatal("native inherited ACL")
	}
	if a = readACL(-1); a.State != ACLUnavailable || a.Cause != InvalidDescriptor {
		t.Fatal("bad descriptor diagnostic")
	}
}
