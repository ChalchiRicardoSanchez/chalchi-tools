package safecopy

import (
	"encoding/hex"
	"maps"
	"regexp"
	"strings"
)

var wholeID = regexp.MustCompile("^disk[0-9]+$")
var diskID = regexp.MustCompile("^disk[0-9]+(s[0-9]+)*$")
var volumeUUIDPattern = regexp.MustCompile("(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")

type entity struct{ hint, point string }

func devices(p plist, point, leaf string) (map[string]entity, bool) {
	a, ok := p["system-entities"].([]any)
	if !ok || len(a) == 0 || len(a) > 16 {
		return nil, false
	}
	m := map[string]entity{}
	for _, v := range a {
		e, ok := v.(plist)
		id, prefix := strings.CutPrefix(e.str("dev-entry"), "/dev/")
		if !ok || !prefix || !diskID.MatchString(id) {
			return nil, false
		}
		if _, found := m[id]; found {
			return nil, false
		}
		if raw, present := e["mount-point"]; present && (id != leaf || raw != point) {
			return nil, false
		}
		m[id] = entity{e.str("content-hint"), e.str("mount-point")}
	}
	return m, point != "" && m[leaf].point == point
}

func detached(info plist) bool {
	images, ok := info["images"].([]any)
	return ok && len(images) == 0
}

type diskBinding struct {
	controller, registry, store, container, leaf, driver string
	volume                                               [16]byte
}

// Only query identifiers present in both the attach receipt and a fresh
// image listing. Never derive a partition or APFS container from a BSD name.
type diskQueries struct {
	info func(string) plist
	apfs func(string) plist
}

func verifiedDisk(p plist, id string) bool {
	return p.str("DeviceIdentifier") == id && p.str("DeviceNode") == "/dev/"+id &&
		p.str("VirtualOrPhysical") == "Virtual"
}

func bindDisk(k imageKind, receipt, info plist, image, point, source string, mount MountIdentity, driver string, q diskQueries) (diskBinding, bool) {
	var none diskBinding
	live := info.one("images")
	leaf, prefix := strings.CutPrefix(source, "/dev/")
	if !prefix || !diskID.MatchString(leaf) || image == "" || live.str("image-path") != image ||
		driver == "" || mount.Filesystem != k.filesystem || !mount.complete() {
		return none, false
	}
	if _, shadow := live["shadow-path"]; shadow {
		return none, false
	}
	a, ok := devices(receipt, point, leaf)
	b, fresh := devices(live, point, leaf)
	if !ok || !fresh || !maps.Equal(a, b) {
		return none, false
	}
	vol := q.info(point)
	if !verifiedDisk(vol, leaf) || vol["Whole"] != false || vol.str("MountPoint") != point ||
		!volumeUUIDPattern.MatchString(vol.str("VolumeUUID")) || vol.str("FilesystemType") != k.filesystem ||
		vol.str("TypeBundle") != k.filesystem || vol["WritableVolume"] != true {
		return none, false
	}
	uuid, err := hex.DecodeString(strings.ReplaceAll(vol.str("VolumeUUID"), "-", ""))
	if err != nil || len(uuid) != 16 || [16]byte(uuid) != mount.Volume {
		return none, false
	}
	bind := diskBinding{leaf: leaf, driver: driver, volume: mount.Volume, store: leaf}
	if k.filesystem == "apfs" {
		bind.container = vol.str("APFSContainerReference")
		if _, exists := a[bind.container]; !exists || !wholeID.MatchString(bind.container) ||
			bind.container == leaf || vol.str("ParentWholeDisk") != bind.container {
			return none, false
		}
		container := q.apfs(bind.container).one("Containers")
		child := container.one("Volumes")
		bind.store = container.one("PhysicalStores").str("DeviceIdentifier")
		if container.str("ContainerReference") != bind.container || child.str("DeviceIdentifier") != leaf ||
			!strings.EqualFold(child.str("APFSVolumeUUID"), vol.str("VolumeUUID")) ||
			bind.store == leaf || bind.store == bind.container {
			return none, false
		}
	}
	if _, exists := a[bind.store]; !exists {
		return none, false
	}
	store := q.info("/dev/" + bind.store)
	if !verifiedDisk(store, bind.store) || store["Whole"] != false {
		return none, false
	}
	if bind.store == leaf {
		// The device query must corroborate the independent mount query.
		for _, key := range []string{"ParentWholeDisk", "VolumeUUID", "MountPoint", "FilesystemType", "TypeBundle"} {
			if store.str(key) != vol.str(key) {
				return none, false
			}
		}
		if store["WritableVolume"] != true {
			return none, false
		}
	}
	bind.controller = store.str("ParentWholeDisk")
	if _, exists := a[bind.controller]; !exists || !wholeID.MatchString(bind.controller) ||
		bind.controller == bind.container || bind.controller == bind.store || bind.controller == leaf {
		return none, false
	}
	controller := q.info("/dev/" + bind.controller)
	bind.registry = controller.str("DeviceTreePath")
	if !verifiedDisk(controller, bind.controller) || controller["Whole"] != true ||
		controller.str("BusProtocol") != "Disk Image" || bind.registry == "" {
		return none, false
	}
	for id, e := range a {
		if id == bind.controller || id == bind.container || id == leaf || id == bind.store {
			continue
		}
		// Some partition maps also expose an unmounted EFI slice.
		if e.hint != "EFI" || e.point != "" {
			return none, false
		}
		efi := q.info("/dev/" + id)
		if !verifiedDisk(efi, id) || efi.str("ParentWholeDisk") != bind.controller || efi["Whole"] != false {
			return none, false
		}
	}
	return bind, true
}
