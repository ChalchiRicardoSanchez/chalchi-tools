package config

import (
	"math"
	"strings"
	"unicode"

	"github.com/ChalchiRicardoSanchez/chalchi-tools/internal/network"
	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/plugin/loaderlimits"
)

const maxBytes = 64 << 10

func ValidLanguage(s string) bool { return s == "en" || s == "es" }
func ValidLevel(s string) bool {
	return s == "debug" || s == "info" || s == "warn" || s == "error"
}

// Decode into defaults so explicit zero and false survive the merge.
// Published settings never include a partially decoded document.
func decode(data []byte) (Config, error) {
	if len(data) > maxBytes {
		return Config{}, ErrInvalid
	}
	limits := loaderlimits.New(loaderlimits.DepthValue(8), loaderlimits.AliasValue(0))
	var doc yaml.Node
	if err := yaml.Load(data, &doc, yaml.WithPlugin(limits)); err != nil ||
		len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode || !allowed(&doc, "") {
		return Config{}, ErrInvalid
	}
	c := Defaults()
	c.Version = 0 // A supplied document must declare its version.
	if err := doc.Load(&c, yaml.WithKnownFields(), yaml.WithUniqueKeys()); err != nil || c.Version != 1 {
		return Config{}, ErrInvalid
	}
	return c, nil
}

// Check YAML types before struct decoding to disallow implicit coercion,
// null-as-missing, aliases and merge keys.
func allowed(n *yaml.Node, field string) bool {
	if n.Style&yaml.TaggedStyle != 0 || n.Tag == "!" || n.Anchor != "" {
		return false
	}
	switch n.Kind {
	case yaml.DocumentNode, yaml.SequenceNode:
		for _, child := range n.Content {
			if !allowed(child, "") {
				return false
			}
		}
		return true
	case yaml.MappingNode:
		for i := 0; i < len(n.Content); i += 2 {
			key := n.Content[i]
			if key.Kind != yaml.ScalarNode || !allowed(key, "") || key.Value == "<<" || !allowed(n.Content[i+1], key.Value) {
				return false
			}
		}
		return true
	case yaml.ScalarNode:
		switch field {
		case "version", "retries", "max_consecutive_errors", "threshold_gib", "min_free_gib", "history_retention_days":
			return n.ShortTag() == "!!int"
		case "dry_run", "require_confirmation", "require_active_version_detection", "protect_release",
			"protect_unknown_archives", "include_dependencies", "refuse_active_builds":
			return n.ShortTag() == "!!bool"
		case "delay":
			if n.ShortTag() == "!!int" && n.Value == "0" {
				// Go accepts unitless zero. Decode it through time.ParseDuration.
				n.Tag = "!!str"
			}
		}
		return n.ShortTag() == "!!str"
	default:
		return false
	}
}

func (c Config) validate() error {
	if !ValidLanguage(c.General.Language) || !ValidLevel(c.Logging.Level) || c.Network.Timeout <= 0 || !network.ValidProvider(c.Network.PublicIPProvider) {
		return ErrInvalid
	}
	x := c.Copy
	if x.Delay < 0 || x.Retries < 0 || x.Retries > 63 || x.RetryBackoff <= 0 ||
		x.MaxConsecutiveErrors <= 0 || x.Checksum != "sha256" {
		return ErrInvalid
	}
	// Sum of all waits is backoff * (2^retries - 1).
	if x.Retries > 0 && uint64(x.RetryBackoff) > math.MaxInt64/((uint64(1)<<x.Retries)-1) {
		return ErrInvalid
	}
	s, m := c.SystemCleanup, c.MobileCleanup
	if !c.Cleanup.DryRun || !c.Cleanup.RequireConfirmation || !s.RequireActiveVersionDetection ||
		!m.ProtectRelease || !m.ProtectUnknownArchives || m.IncludeDependencies || !m.RefuseActiveBuilds ||
		s.ThresholdGiB <= 0 || s.MinFreeGiB <= 0 || s.HistoryRetentionDays <= 0 {
		return ErrInvalid
	}
	for _, list := range [][]string{s.ProtectedNDK, s.ProtectedRuntime, s.ProtectedDevice, s.ProtectedStudio} {
		for _, entry := range list {
			if strings.TrimSpace(entry) == "" || strings.IndexFunc(entry, unicode.IsControl) >= 0 {
				return ErrInvalid
			}
		}
	}
	return nil
}
