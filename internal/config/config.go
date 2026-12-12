// Package config validates settings without performing any configured operation.
package config

import (
	"errors"
	"time"

	"github.com/ChalchiRicardoSanchez/chalchi-tools/internal/network"
)

var (
	ErrInvalid = errors.New("invalid configuration")
	ErrRead    = errors.New("configuration read failed")
)

type Config struct {
	Version int
	General struct{ Language string }
	Copy    struct {
		Delay                time.Duration
		Retries              int
		RetryBackoff         time.Duration `yaml:"retry_backoff"`
		MaxConsecutiveErrors int           `yaml:"max_consecutive_errors"`
		Checksum             string
	}
	Cleanup struct {
		DryRun              bool `yaml:"dry_run"`
		RequireConfirmation bool `yaml:"require_confirmation"`
	}
	Network struct {
		Timeout          time.Duration
		PublicIPProvider string `yaml:"public_ip_provider"`
	}
	Logging       struct{ Level string }
	SystemCleanup struct {
		ThresholdGiB                  int      `yaml:"threshold_gib"`
		MinFreeGiB                    int      `yaml:"min_free_gib"`
		ProtectedNDK                  []string `yaml:"protected_ndk"`
		ProtectedRuntime              []string `yaml:"protected_runtime"`
		ProtectedDevice               []string `yaml:"protected_device"`
		ProtectedStudio               []string `yaml:"protected_studio"`
		RequireActiveVersionDetection bool     `yaml:"require_active_version_detection"`
		HistoryRetentionDays          int      `yaml:"history_retention_days"`
	} `yaml:"system_cleanup"`
	MobileCleanup struct {
		ProtectRelease         bool `yaml:"protect_release"`
		ProtectUnknownArchives bool `yaml:"protect_unknown_archives"`
		IncludeDependencies    bool `yaml:"include_dependencies"`
		RefuseActiveBuilds     bool `yaml:"refuse_active_builds"`
	} `yaml:"mobile_cleanup"`
}

func Defaults() Config {
	var c Config
	c.Version = 1
	c.General.Language = "en"
	c.Logging.Level = "info"
	c.Copy.Delay = 250 * time.Millisecond
	c.Copy.Retries = 3
	c.Copy.RetryBackoff = time.Second
	c.Copy.MaxConsecutiveErrors = 3
	c.Copy.Checksum = "sha256"
	c.Network.Timeout = 5 * time.Second
	c.Network.PublicIPProvider = network.DualProvider
	c.Cleanup.DryRun = true
	c.Cleanup.RequireConfirmation = true
	s := &c.SystemCleanup
	s.ThresholdGiB = 5
	s.MinFreeGiB = 100
	s.ProtectedNDK = []string{}
	s.ProtectedRuntime = []string{}
	s.ProtectedDevice = []string{}
	s.ProtectedStudio = []string{}
	s.RequireActiveVersionDetection = true
	s.HistoryRetentionDays = 30
	c.MobileCleanup.ProtectRelease = true
	c.MobileCleanup.ProtectUnknownArchives = true
	c.MobileCleanup.RefuseActiveBuilds = true
	return c
}
