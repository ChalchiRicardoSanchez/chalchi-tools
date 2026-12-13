//go:build !darwin

package safecopy

import "testing"

func TestUnsupportedPlatform(t *testing.T) {
	r, err := OpenRoot("synthetic")
	if err != NotSupported || r != nil {
		t.Fatal("unexpected adapter")
	}
	if _, err = r.Revalidate(); err != NotSupported {
		t.Fatal("unexpected revalidation")
	}
	if _, err = r.Inspect("file"); err != NotSupported {
		t.Fatal("unexpected inspection")
	}
}
