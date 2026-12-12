package i18n

import (
	"strings"
	"testing"
)

func TestCatalogs(t *testing.T) {
	if len(english) != len(spanish) {
		t.Fatal("catalog sizes differ")
	}
	for key, en := range english {
		es := Message("es", key)
		if es == "" || en == "" || strings.Count(es, "%s") != strings.Count(en, "%s") || en == es {
			t.Errorf("inconsistent translation %s", key)
		}
		if Message("en", key) != en || Message("", key) != en {
			t.Errorf("missing English fallback %s", key)
		}
	}
}
