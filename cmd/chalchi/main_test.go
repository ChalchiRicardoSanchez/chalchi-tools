package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// Re-enter the compiled entry point in a child with no inherited application
// settings. No compiler, package downloads or shell scripts run in these tests.
func TestMain(m *testing.M) {
	if os.Getenv("CHALCHI_TEST_ENTRYPOINT") == "1" {
		main()
		return
	}
	m.Run()
}

func TestRun(t *testing.T) {
	var out, diag bytes.Buffer
	if code := run([]string{"version"}, &out, &diag); code != 0 || out.String() != "chalchi dev\n" || diag.Len() != 0 {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out.String(), diag.String())
	}
}

func child(t *testing.T, dir string, args ...string) *exec.Cmd {
	t.Helper()
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Dir = dir
	cmd.Env = []string{"HOME=" + dir, "XDG_CONFIG_HOME=" + dir, "AppData=" + dir, "TMPDIR=" + dir, "GORACE=atexit_sleep_ms=0"}
	if testing.CoverMode() != "" {
		// Instrumentation output belongs outside the read-only fixture.
		cmd.Env = append(cmd.Env, "GOCOVERDIR="+t.TempDir())
	}
	return cmd
}

func exitStatus(t *testing.T, err error) int {
	t.Helper()
	if err == nil {
		return 0
	}
	var e *exec.ExitError
	if !errors.As(err, &e) {
		t.Fatal(err)
	}
	return e.ExitCode()
}

type fileState struct {
	Mode     fs.FileMode
	Modified time.Time
	Digest   [32]byte
}

func snapshot(t *testing.T, dir string) map[string]fileState {
	t.Helper()
	result := make(map[string]fileState)
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		state := fileState{Mode: info.Mode(), Modified: info.ModTime()}
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			state.Digest = sha256.Sum256(data)
		}
		result[path] = state
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestReadOnlyCLI(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(name, dir)
	}
	base, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	userDir := filepath.Join(base, "chalchi")
	if rel, err := filepath.Rel(dir, userDir); err != nil || !filepath.IsLocal(rel) {
		t.Fatal("configuration escaped the isolated home")
	}
	if err := os.MkdirAll(userDir, 0700); err != nil {
		t.Fatal(err)
	}
	for path, contents := range map[string]string{
		filepath.Join(userDir, "config.yaml"): "version: 999",
		filepath.Join(dir, "valid file.yaml"): "version: 1\ngeneral: {language: es}",
	} {
		if err := os.WriteFile(path, []byte(contents), 0400); err != nil {
			t.Fatal(err)
		}
	}
	for current := userDir; ; current = filepath.Dir(current) {
		path := current
		if err := os.Chmod(path, 0500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.Chmod(path, 0700); err != nil {
				t.Error(err)
			}
		})
		if current == dir {
			break
		}
	}

	for _, tc := range []struct {
		args   []string
		status int
		result string
	}{
		{nil, 0, "Chalchi Tools"},
		{[]string{"--help", "--lang", "es"}, 0, "Uso"},
		{[]string{"version"}, 0, "chalchi dev"},
		{[]string{"version", "--json"}, 0, `"version":"dev"`},
		{[]string{"version", "extra"}, 2, ""},
		{[]string{"network"}, 0, "Network utilities"},
		{[]string{"network", "ip", "--help", "--lang", "es", "--json"}, 0, "Utilidades de red"},
		{[]string{"network", "interfaces", "--json"}, 2, `"code":"invalid_config"`},
		{[]string{"network", "ip", "--public", "--local", "--json"}, 2, `"code":"invalid_arguments"`},
		{[]string{"config", "validate"}, 2, ""},
		{[]string{"config", "validate", "--json"}, 2, `"code":"invalid_config"`},
		{[]string{"config", "validate", "--config", "missing"}, 1, ""},
		{[]string{"config", "validate", "--config", "valid file.yaml", "--json"}, 0, `"language":"es"`},
	} {
		before := snapshot(t, dir)
		cmd := child(t, dir, tc.args...)
		cmd.Env = append(cmd.Env, "CHALCHI_TEST_ENTRYPOINT=1")
		var out, diag bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &diag
		status := exitStatus(t, cmd.Run())
		if status != tc.status || !bytes.Contains(out.Bytes(), []byte(tc.result)) ||
			(tc.result == "" && out.Len() != 0) || (status == 0) != (diag.Len() == 0) {
			t.Errorf("%q: %d stdout=%q stderr=%q", tc.args, status, out.String(), diag.String())
		}
		if !reflect.DeepEqual(before, snapshot(t, dir)) {
			t.Fatalf("filesystem changed for %q", tc.args)
		}
	}
}
