package cli

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func isolated(t *testing.T) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(name, dir)
	}
	t.Setenv("CHALCHI_LANG", "en")
	t.Setenv("CHALCHI_LOG_LEVEL", "info")
	t.Chdir(dir)
}

func invoke(ctx context.Context, args ...string) (int, string, string) {
	var out, diag bytes.Buffer
	code := Run(ctx, args, &out, &diag)
	return code, out.String(), diag.String()
}

func TestFreshHelpAndVersion(t *testing.T) {
	isolated(t)
	t.Setenv("CHALCHI_LANG", "bad")
	t.Setenv("CHALCHI_LOG_LEVEL", "bad")
	code, bare, err := invoke(t.Context())
	if code != 0 || err != "" || !strings.Contains(bare, "Usage") || !strings.Contains(bare, "config validate") || !strings.Contains(bare, "network ip") {
		t.Fatal(code, bare, err)
	}
	for _, part := range []string{"completion", "copy", "cleanup", "system", "mobile"} {
		if strings.Contains(bare, part) {
			t.Fatalf("unexpected %s in help", part)
		}
	}
	code, es, err := invoke(t.Context(), "--lang", "es", "--help")
	if code != 0 || err != "" || !strings.Contains(es, "Uso") || !strings.Contains(es, "Muestra") {
		t.Fatal(code, es, err)
	}
	if code, out, diag := invoke(t.Context(), "--help"); code != 0 || out != bare || diag != "" {
		t.Fatal("command state leaked across calls")
	}
	if code, out, diag := invoke(t.Context(), "version"); code != 0 || out != "chalchi dev\n" || diag != "" {
		t.Fatal(code, out, diag)
	}
}

func TestArgumentFailures(t *testing.T) {
	isolated(t)
	for _, args := range [][]string{
		{"--unknown"}, {"hidden"}, {"version", "extra"}, {"version", "--config", "path"},
		{"version", "extra", "--help"}, {"config"}, {"config", "wrong"}, {"config", "validate", "extra"},
		{"config", "validate", "--config="}, {"config", "validate", "--config"}, {"--log-level", "trace"},
		{"--lang", ""}, {"--lang", "fr", "--help"}, {"--json"}, {"completion"}, {"__complete", "version"}, {"__completeNoDesc", "version"},
		{"network", "unknown"}, {"copy"}, {"cleanup"}, {"dev", "scan"},
	} {
		code, out, diag := invoke(t.Context(), args...)
		if code != 2 || out != "" || diag != "Invalid arguments. Run chalchi --help.\n" {
			t.Errorf("%q: %d %q %q", args, code, out, diag)
		}
	}
}

func TestJSON(t *testing.T) {
	isolated(t)
	if err := os.WriteFile("bad", []byte("version: 2"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"en", "es"} {
		for _, test := range []struct {
			args []string
			code int
			want string
		}{
			{[]string{"version"}, 0, `{"schema_version":1,"status":"ok","version":"dev"}`},
			{[]string{"config", "validate"}, 0, `{"schema_version":1,"status":"ok","language":"` + lang + `","log_level":"info"}`},
			{[]string{"config", "validate", "--config", "bad"}, 2, `{"schema_version":1,"status":"error","code":"invalid_config"}`},
			{[]string{"config", "validate", "--config", "missing"}, 1, `{"schema_version":1,"status":"error","code":"config_read_failed"}`},
			{[]string{"version", "extra"}, 2, `{"schema_version":1,"status":"error","code":"invalid_arguments"}`},
		} {
			args := append(test.args, "--lang", lang, "--json")
			code, out, diag := invoke(t.Context(), args...)
			if code != test.code || out != test.want+"\n" || (code == 0) != (diag == "") {
				t.Errorf("%q: %d %q %q", args, code, out, diag)
			}
			if code != 0 && lang == "es" && !strings.Contains(diag, "configuración") && !strings.Contains(diag, "Configuración") && !strings.Contains(diag, "Argumentos") {
				t.Errorf("English error for Spanish request: %s", diag)
			}
		}
	}
}

func TestValidationAndPrivacy(t *testing.T) {
	isolated(t)
	t.Setenv("CHALCHI_LANG", "es")
	t.Setenv("CHALCHI_LOG_LEVEL", "warn")
	if code, _, diag := invoke(t.Context(), "config", "validate", "--config", "missing"); code != 1 || !strings.Contains(diag, "No se pudo leer") {
		t.Fatalf("missing Spanish diagnostic: %d %q", code, diag)
	}
	if err := os.WriteFile("user.yaml", []byte("version: 1\nlogging: {level: info}"), 0600); err != nil {
		t.Fatal(err)
	}
	code, out, diag := invoke(t.Context(), "config", "validate", "--config", "user.yaml", "--log-level", "debug")
	if code != 0 || out != "Configuración válida (idioma es, nivel de registro debug).\n" || diag != `{"level":"DEBUG","msg":"command_completed"}`+"\n" {
		t.Fatal(code, out, diag)
	}
	secret := "SECRET_TOKEN-192.0.2.10\x1b[31m"
	if err := os.WriteFile("broken", []byte("version: 1\npassword: "+secret), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"--" + secret}, {"--lang", secret}, {"version", "--json", "--log-level", secret},
		{"config", "validate", "--config", "broken", "--log-level", "debug"},
		{"config", "validate", "--json", "--config", filepath.Join("private", secret)},
	} {
		code, out, diag := invoke(t.Context(), args...)
		if code == 0 || strings.Count(diag, "\n") != 1 {
			t.Fatal("expected one error")
		}
		for _, s := range []string{"private", "broken", "password", "SECRET_TOKEN", "192.0.2.10", "\x1b", "[31m", "yaml:"} {
			if strings.Contains(out+diag, s) {
				t.Errorf("exposed %q", s)
			}
		}
	}
}

func TestCancellation(t *testing.T) {
	isolated(t)
	for _, cause := range []error{context.Canceled, errors.New("private cause"), ErrTerminated} {
		ctx, cancel := context.WithCancelCause(t.Context())
		cancel(cause)
		code, out, diag := invoke(ctx, "config", "validate", "--json")
		status, key := 130, "interrupted"
		if cause == ErrTerminated {
			status, key = 143, "terminated"
		}
		if code != status || out != `{"schema_version":1,"status":"error","code":"`+key+`"}`+"\n" || strings.Contains(diag, "private") {
			t.Fatal(code, out, diag)
		}
	}
	ctx, cancel := context.WithDeadline(t.Context(), time.Unix(0, 0))
	defer cancel()
	if code, out, _ := invoke(ctx, "version"); code != 130 || out != "" {
		t.Fatal(code, out)
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestOutputFailure(t *testing.T) {
	var diag bytes.Buffer
	if code := Run(t.Context(), []string{"version", "--json"}, brokenWriter{}, &diag); code != 1 || diag.String() != "Could not write the result.\n" {
		t.Fatal(code, diag.String())
	}
}
