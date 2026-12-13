//go:build darwin && !cgo

package safecopy

import "testing"

func TestMissingCapabilityAdapter(t *testing.T) {
	o, err := openFixture(t, fixture(t)).Revalidate()
	must(t, err)
	if o.Capabilities != (VolumeCapabilities{}) || o.Mount.complete() || o.Trust == "" || readACL(-1).State != ACLUnavailable {
		t.Fatal("non-cgo evidence must fail closed")
	}
}
