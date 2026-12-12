package cli

import (
	"context"
	"os"

	"github.com/spf13/cobra"

	"github.com/ChalchiRicardoSanchez/chalchi-tools/internal/config"
)

func (in *invocation) load(ctx context.Context, cmd *cobra.Command) (config.Config, error) {
	opts := config.Options{Path: in.path}
	if cmd.Flags().Changed("lang") {
		opts.Language = &in.lang
	}
	if cmd.Flags().Changed("log-level") {
		opts.Level = &in.level
	}
	settings, err := config.Load(ctx, opts)
	if config.ValidLanguage(settings.General.Language) {
		in.lang = settings.General.Language
	} else if err != nil && opts.Language == nil {
		// A missing or undecodable file still permits the language override.
		if lang := os.Getenv("CHALCHI_LANG"); config.ValidLanguage(lang) {
			in.lang = lang
		}
	}
	in.level = settings.Logging.Level
	return settings, err
}
