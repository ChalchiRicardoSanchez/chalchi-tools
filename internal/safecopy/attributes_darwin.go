//go:build darwin && cgo

package safecopy

/*
#include <sys/attr.h>
#include <sys/acl.h>
#include <unistd.h>
#include <stddef.h>

_Static_assert(sizeof(attribute_set_t) == 20 && sizeof(vol_capabilities_attr_t) == 32 &&
	VOL_CAPABILITIES_FORMAT == 0 && VOL_CAPABILITIES_INTERFACES == 1, "attribute layout");
_Static_assert(ATTR_CMN_RETURNED_ATTRS == 0x80000000 && ATTR_VOL_INFO == 0x80000000 &&
	ATTR_VOL_CAPABILITIES == 0x20000 && ATTR_VOL_UUID == 0x40000 &&
	ATTR_CMN_EXTENDED_SECURITY == 0x400000, "attribute masks");
_Static_assert(VOL_CAP_FMT_HARDLINKS == 4 && VOL_CAP_FMT_CASE_SENSITIVE == 0x100 &&
	VOL_CAP_FMT_CASE_PRESERVING == 0x200 && VOL_CAP_FMT_NO_PERMISSIONS == 0x400000 &&
	VOL_CAP_INT_EXTENDED_SECURITY == 0x400 && VOL_CAP_INT_EXTENDED_ATTR == 0x4000 && VOL_CAP_INT_RENAME_EXCL == 0x80000, "capability masks");
_Static_assert(sizeof(attrreference_t) == 8 && KAUTH_FILESEC_MAGIC == 0x012cc16d &&
	KAUTH_FILESEC_NOACL == 0xffffffff && offsetof(struct kauth_filesec, fsec_entrycount) == 36 &&
	offsetof(struct kauth_filesec, fsec_ace) == 44, "file security layout");

_Static_assert(KAUTH_ACL_MAX_ENTRIES == 128 && sizeof(struct kauth_ace) == 24 &&
    offsetof(struct kauth_ace, ace_flags) == 16 && offsetof(struct kauth_ace, ace_rights) == 20 &&
    KAUTH_ACE_INHERITED == 16 && KAUTH_ACE_PERMIT == 1 && KAUTH_ACE_DENY == 2 &&
    (KAUTH_VNODE_GENERIC_WRITE_BITS | KAUTH_VNODE_TAKE_OWNERSHIP) == 0x3574, "ACE layout");

static int read_attrs(int fd, attrgroup_t common, attrgroup_t volume, void *out, size_t size) {
	struct attrlist request = {0};
	request.bitmapcount = ATTR_BIT_MAP_COUNT;
	request.commonattr = ATTR_CMN_RETURNED_ATTRS | common;
	request.volattr = volume;
	return fgetattrlist(fd, &request, out, size, FSOPT_REPORT_FULLSIZE);
}
*/
import "C"

import (
	"syscall"
	"unsafe"
)

// The caller retains the fd. C borrows pointer-free Go storage only for the
// synchronous call. No buffer, path or raw errno escapes the adapter.
func attributes(fd int, common, volume uint32) ([]byte, Reason) {
	var b [4096]byte
	if fd < 0 || int(C.int(fd)) != fd {
		return nil, InvalidDescriptor
	}
	rc, err := C.read_attrs(C.int(fd), C.attrgroup_t(common), C.attrgroup_t(volume), unsafe.Pointer(&b[0]), C.size_t(len(b)))
	if rc != 0 {
		switch err {
		case syscall.EACCES, syscall.EPERM:
			return nil, AccessDenied
		case syscall.ENOTSUP, syscall.ENOSYS:
			return nil, NotSupported
		case syscall.EBADF:
			return nil, InvalidDescriptor
		case syscall.ERANGE:
			return nil, Truncated
		default:
			return nil, Unavailable
		}
	}
	n := word(b[:])
	if n > uint32(len(b)) {
		return nil, Truncated
	}
	if n < headerSize {
		return nil, Malformed
	}
	return b[:n], ""
}

func readVolume(fd int) ([16]byte, VolumeCapabilities) {
	uuid, _ := attributes(fd, 0, volumeInfo|volumeUUID)
	raw, _ := attributes(fd, 0, volumeInfo|volumeCaps)
	caps, _ := decodeCapabilities(raw)
	return decodeVolume(uuid), caps
}

func readACL(fd int) ACLResult { return decodeACL(attributes(fd, security, 0)) }
