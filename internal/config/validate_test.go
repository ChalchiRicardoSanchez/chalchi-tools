package config

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v4"
)

func TestReferenceDefaults(t *testing.T) {
	data, err := os.ReadFile("../../configs/default.yaml")
	if err != nil {
		t.Fatal(err)
	}
	// Decode into a zero value so omitted nonzero defaults cannot be hidden.
	var ref Config
	if err := yaml.Load(data, &ref, yaml.WithKnownFields()); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ref, Defaults()) {
		t.Fatalf("reference differs from typed defaults: %+v", ref)
	}
	parsed, err := decode(data)
	if err != nil || parsed.validate() != nil || !reflect.DeepEqual(parsed, ref) {
		t.Fatal("reference must pass the production decoder")
	}
}

func TestStrictYAML(t *testing.T) {
	for _, text := range []string{
		"", "# comment", "{}", "[]", "1", "version: 2", "version: 1.0", "version: '1'",
		"version: 1\nversion: 1", "version: 1\n---\nversion: 1", "version: 1\n---\n[",
		"version: !!int 1", "version: 1\nlogging: {level: ! warn}", "version: 1\ncopy: &a {}\nnetwork: *a",
		"version: 1\ncopy: {<<: {retries: 0}}", "version: 1\ncopy: {delay: null}",
		"version: 1\nother: true", "version: 1\ncopy: {typo: 1}",
		"version: 1\ncopy: {retries: 1, retries: 0}", "version: 1\ncopy: {retries: 2.0}",
		"version: 1\ncopy: {retries: '0'}", "version: 1\ncopy: {delay: 3}",
		"version: 1\ncopy: {delay: nonsense}", "version: 1\ncopy: {delay: 999999999999999999999h}",
		"version: 1\nnetwork: [5s]", "version: 1\ncleanup: {dry_run: 'true'}",
		"version: 1\ncleanup: {dry_run: yes}", "version: 1\ngeneral: {language: 3}",
		"version: 1\nsystem_cleanup: {protected_ndk: [123]}",
		"version: 1\nsystem_cleanup: {protected_ndk: [null]}",
		"version: 1\ncopy: " + strings.Repeat("[", 100) + strings.Repeat("]", 100),
		"version: 1\n#" + strings.Repeat("x", maxBytes),
	} {
		if _, err := decode([]byte(text)); !errors.Is(err, ErrInvalid) {
			t.Errorf("accepted %.80q", text)
		}
	}
	doc := "version: 1\n#"
	if _, err := decode([]byte(doc + strings.Repeat("x", maxBytes-len(doc)))); err != nil {
		t.Fatal(err)
	}
}

func TestPolicy(t *testing.T) {
	for _, field := range []string{
		"general: {language: fr}", "logging: {level: trace}",
		"copy: {delay: -1s}", "copy: {retries: -1}", "copy: {retries: 64}",
		"copy: {retries: 5, retry_backoff: 100000h}", "copy: {retry_backoff: 0s}",
		"copy: {max_consecutive_errors: 0}", "copy: {checksum: md5}",
		"network: {timeout: 0s}", "network: {timeout: -1s}",
		"cleanup: {require_confirmation: false}", "cleanup: {dry_run: false}",
		"system_cleanup: {threshold_gib: 0}", "system_cleanup: {min_free_gib: -1}",
		"system_cleanup: {history_retention_days: 0}",
		"system_cleanup: {require_active_version_detection: false}",
		"system_cleanup: {protected_ndk: ['  ']}",
		`system_cleanup: {protected_device: ["bad\nname"]}`,
		"mobile_cleanup: {include_dependencies: true}", "mobile_cleanup: {protect_release: false}",
		"mobile_cleanup: {protect_unknown_archives: false}", "mobile_cleanup: {refuse_active_builds: false}",
	} {
		cfg, err := decode([]byte("version: 1\n" + field))
		if err != nil {
			t.Errorf("unexpected type rejection for %s", field)
			continue
		}
		if cfg.validate() != ErrInvalid {
			t.Errorf("allowed %s", field)
		}
	}
}

func TestDurations(t *testing.T) {
	for input, want := range map[string]time.Duration{"0": 0, "'0'": 0, "0s": 0, "1m5s": 65 * time.Second, "1.5ms": 1500 * time.Microsecond} {
		cfg, err := decode([]byte("version: 1\ncopy: {delay: " + input + ", retries: 0}"))
		if err != nil || cfg.validate() != nil || cfg.Copy.Delay != want || cfg.Copy.Retries != 0 || cfg.Copy.RetryBackoff != time.Second {
			t.Errorf("delay %s: %+v, %v", input, cfg.Copy, err)
		}
	}
}

func FuzzConfig(f *testing.F) {
	for _, seed := range []string{"version: 1", "version: 1\ncopy: {delay: 0}", "version: 1\n---", "x: &x [*x]", string([]byte{0xff, 0})} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		c, err := decode(data)
		if err != nil {
			if err != ErrInvalid {
				t.Fatal("unexpected raw parser error")
			}
			return
		}
		if len(data) > maxBytes || c.Version != 1 {
			t.Fatal("invalid document accepted")
		}
		other, err := decode(data)
		if err != nil || !reflect.DeepEqual(c, other) || c.validate() != other.validate() {
			t.Fatal("nondeterministic decode")
		}
	})
}

func TestNetworkSettings(t *testing.T) {
	isolate(t)
	t.Setenv("CHALCHI_NETWORK_TIMEOUT", "1ns")
	t.Setenv("CHALCHI_NETWORK_PUBLIC_IP_PROVIDER", "https://untrusted.invalid")
	fixture(t, "old.yaml", "version: 1\nnetwork: {timeout: 7s}")
	c, err := Load(t.Context(), Options{Path: "old.yaml"})
	if err != nil || c.Network.Timeout != 7*time.Second || c.Network.PublicIPProvider != "https://api64.ipify.org" {
		t.Fatal("old configuration incompatible")
	}
	for _, url := range []string{"https://api.ipify.org", "https://api6.ipify.org", "https://api64.ipify.org"} {
		c, err := decode([]byte("version: 1\nnetwork: {public_ip_provider: '" + url + "'}"))
		if err != nil || c.validate() != nil || c.Network.PublicIPProvider != url || c.Network.Timeout != 5*time.Second {
			t.Fatal("provider rejected")
		}
	}
	for _, url := range []string{"", "http://api.ipify.org", "https://user:pass@api.ipify.org", "https://api.ipify.org:443", "https://api.ipify.org/", "https://api.ipify.org/a", "https://api.ipify.org?format=json", "https://api.ipify.org#", "https://api.ipify.org.evil.invalid", "https://API.ipify.org", " https://api.ipify.org"} {
		c, err := decode([]byte("version: 1\nnetwork: {public_ip_provider: '" + url + "'}"))
		if err != nil || c.validate() != ErrInvalid {
			t.Errorf("allowlist failed for %q", url)
		}
	}
}
