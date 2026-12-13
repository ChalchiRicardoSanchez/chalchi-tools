package safecopy

import "encoding/binary"

// Darwin packs a byte count, attribute_set_t and requested fields at four-byte
// alignment. The cgo build checks these wire constants against the SDK.
const (
	headerSize         = 24
	returned           = 0x80000000
	volumeInfo         = 0x80000000
	volumeCaps         = 0x20000
	volumeUUID         = 0x40000
	security           = 0x400000
	hardLinks          = 0x4
	caseSensitive      = 0x100
	casePreserving     = 0x200
	noPermissions      = 0x400000
	extendedSecurity   = 0x400
	extendedAttributes = 0x4000
	renameExclusive    = 0x80000
)

func word(b []byte) uint32 { return binary.LittleEndian.Uint32(b) }

func payload(b []byte, common, volume uint32) ([]byte, bool) {
	if len(b) < headerSize || uint64(word(b)) != uint64(len(b)) ||
		word(b[4:]) != returned|common || word(b[8:]) != volume ||
		word(b[12:])|word(b[16:])|word(b[20:]) != 0 {
		return nil, false
	}
	return b[headerSize:], true
}

func declared(bits, valid, mask uint32) CapabilityState {
	if valid&mask == 0 {
		return Unknown
	}
	if bits&mask != 0 {
		return Declared
	}
	return Unsupported
}

func decodeCapabilities(b []byte) (VolumeCapabilities, bool) {
	p, ok := payload(b, 0, volumeCaps)
	if !ok || len(p) != 32 {
		return VolumeCapabilities{}, false
	}
	format, interfaces := word(p), word(p[4:])
	validFormat, validInterfaces := word(p[16:]), word(p[20:])
	return VolumeCapabilities{
		RenameExclusive:    declared(interfaces, validInterfaces, renameExclusive),
		HardLinks:          declared(format, validFormat, hardLinks),
		CaseSensitive:      declared(format, validFormat, caseSensitive),
		CasePreserving:     declared(format, validFormat, casePreserving),
		NoPermissions:      declared(format, validFormat, noPermissions),
		ExtendedSecurity:   declared(interfaces, validInterfaces, extendedSecurity),
		ExtendedAttributes: declared(interfaces, validInterfaces, extendedAttributes),
	}, true
}

func decodeVolume(b []byte) [16]byte {
	p, ok := payload(b, 0, volumeUUID)
	if !ok || len(p) != 16 {
		return [16]byte{}
	}
	return [16]byte(p)
}
