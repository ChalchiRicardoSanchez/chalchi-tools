package logging

import (
	"bytes"
	"testing"
)

func TestOnlyFixedDebugEvent(t *testing.T) {
	var b bytes.Buffer
	for _, level := range []string{"", "info", "warn", "error", "debug\x1b[32m", "private-token"} {
		Success(&b, level)
	}
	if b.Len() != 0 {
		t.Fatal("unexpected log output")
	}
	Success(&b, "debug")
	if b.String() != `{"level":"DEBUG","msg":"command_completed"}`+"\n" {
		t.Fatal("unexpected fields")
	}
}
