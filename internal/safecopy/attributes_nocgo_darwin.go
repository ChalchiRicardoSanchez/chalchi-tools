//go:build darwin && !cgo

package safecopy

func readVolume(int) ([16]byte, VolumeCapabilities) {
	return [16]byte{}, VolumeCapabilities{}
}

func readACL(int) ACLResult { return ACLResult{State: ACLUnavailable, Cause: NotSupported} }
