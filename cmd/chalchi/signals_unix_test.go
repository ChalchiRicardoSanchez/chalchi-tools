//go:build unix

package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"syscall"
	"testing"

	"github.com/ChalchiRicardoSanchez/chalchi-tools/internal/cli"
)

func TestUnixSignals(t *testing.T) {
	if os.Getenv("CHALCHI_SIGNAL_HELPER") == "1" {
		ctx, stop := signalContext()
		fmt.Println("ready")
		<-ctx.Done()
		code := cli.Run(ctx, []string{"version", "--json"}, os.Stdout, os.Stderr)
		stop()
		os.Exit(code)
	}
	for _, tc := range []struct {
		signal syscall.Signal
		status int
		reason string
	}{
		{syscall.SIGINT, 130, "interrupted"},
		{syscall.SIGTERM, 143, "terminated"},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			cmd := child(t, t.TempDir(), "-test.run=^TestUnixSignals$")
			cmd.Env = append(cmd.Env, "CHALCHI_SIGNAL_HELPER=1")
			stdout, err := cmd.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			var diag bytes.Buffer
			cmd.Stderr = &diag
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			r := bufio.NewReader(stdout)
			if ready, err := r.ReadString('\n'); err != nil || ready != "ready\n" {
				t.Fatalf("signal helper not ready: %v", err)
			}
			if err := cmd.Process.Signal(tc.signal); err != nil {
				t.Fatal(err)
			}
			rest, err := io.ReadAll(r)
			if err != nil {
				t.Fatal(err)
			}
			status := exitStatus(t, cmd.Wait())
			want := `{"schema_version":1,"status":"error","code":"` + tc.reason + `"}` + "\n"
			if status != tc.status || string(rest) != want || diag.Len() == 0 {
				t.Fatalf("status=%d stdout=%q stderr=%q", status, rest, diag.String())
			}
		})
	}
}
