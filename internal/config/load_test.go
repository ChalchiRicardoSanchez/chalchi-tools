package config

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func isolate(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(k, dir)
	}
	for _, k := range []string{"CHALCHI_LANG", "CHALCHI_LOG_LEVEL"} {
		t.Setenv(k, "")
		if err := os.Unsetenv(k); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	return dir
}

func fixture(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadPrecedence(t *testing.T) {
	dir := isolate(t)
	base, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(base, "chalchi", "config.yaml")
	if rel, err := filepath.Rel(dir, file); err != nil || !filepath.IsLocal(rel) {
		t.Fatal("configuration escaped the isolated home")
	}
	fixture(t, filepath.Join(dir, "config.yaml"), "bad: syntax")
	check := func(opts Options, lang, level string) Config {
		t.Helper()
		got, err := Load(t.Context(), opts)
		if err != nil || got.General.Language != lang || got.Logging.Level != level {
			t.Fatalf("expected %s/%s, got %s/%s (%v)", lang, level, got.General.Language, got.Logging.Level, err)
		}
		return got
	}
	check(Options{}, "en", "info")
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("implicit settings created")
	}
	fixture(t, file, "version: 1\ngeneral: {language: es}\nlogging: {level: warn}\ncopy: {delay: 0, retries: 0}")
	check(Options{}, "es", "warn")
	fixture(t, "other.yaml", "version: 1")
	check(Options{Path: "other.yaml"}, "en", "info")
	t.Setenv("CHALCHI_LANG", "en")
	t.Setenv("CHALCHI_LOG_LEVEL", "error")
	t.Setenv("CHALCHI_COPY_DELAY", "10s")
	check(Options{}, "en", "error")
	lang, level := "es", "debug"
	got := check(Options{Language: &lang, Level: &level}, "es", "debug")
	if got.Copy.Delay != 0 || got.Copy.Retries != 0 {
		t.Fatal("lost explicit zero")
	}
	t.Setenv("CHALCHI_LANG", "")
	if _, err := Load(t.Context(), Options{}); err != ErrInvalid {
		t.Fatal("empty language accepted")
	}
	check(Options{Language: &lang}, "es", "error")
}

func TestReadFailures(t *testing.T) {
	dir := isolate(t)
	fixture(t, "file", "version: 1")
	fixture(t, "large", string(make([]byte, maxBytes+1)))
	fixture(t, "invalid", "version: 0")
	for path, want := range map[string]error{"missing": ErrRead, dir: ErrInvalid, "large": ErrInvalid, "invalid": ErrInvalid} {
		if _, err := Load(t.Context(), Options{Path: path}); err != want {
			t.Errorf("got %v want %v", err, want)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Load(ctx, Options{Path: "missing"}); err != context.Canceled {
		t.Fatal(err)
	}
}

func TestLinkedPaths(t *testing.T) {
	dir := isolate(t)
	fixture(t, "valid.yaml", "version: 1")
	for name, target := range map[string]string{"link": "valid.yaml", "parent": dir, "broken": "missing"} {
		if err := os.Symlink(target, name); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{"link", "broken", "parent/valid.yaml", "parent/missing"} {
		if _, err := Load(t.Context(), Options{Path: path}); err != ErrInvalid {
			t.Fatalf("link check returned %v", err)
		}
	}
}
