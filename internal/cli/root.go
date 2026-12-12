// Package cli adapts command-line input and output to the read-only operations.
package cli

import (
	"context"
	"errors"
	"io"

	"github.com/spf13/cobra"

	"github.com/ChalchiRicardoSanchez/chalchi-tools/internal/config"
	"github.com/ChalchiRicardoSanchez/chalchi-tools/internal/logging"
	"github.com/ChalchiRicardoSanchez/chalchi-tools/internal/network"
)

const version = "dev"

var errUsage = errors.New("invalid arguments")

func init() {
	// Cobra's Windows Explorer hook can block for input and call os.Exit.
	cobra.MousetrapHelpText = ""
}

type invocation struct {
	lang, level, path string
	json              bool
	action            string
	networkHelp       bool
	options           network.Options
	report            network.Result
}

func (in *invocation) root() *cobra.Command {
	root := &cobra.Command{
		Use: "chalchi", SilenceErrors: true, SilenceUsage: true,
		Args: cobra.NoArgs, Run: func(*cobra.Command, []string) { in.action = "help" },
	}
	// Render help and errors ourselves, without Cobra's raw input or suggestions.
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	root.SetHelpFunc(func(*cobra.Command, []string) { in.action = "help" })
	root.SetHelpCommand(&cobra.Command{Use: "help", Hidden: true, RunE: invalid})
	root.CompletionOptions.DisableDefaultCmd = true
	root.PersistentFlags().StringVar(&in.lang, "lang", "", "en|es")
	root.PersistentFlags().StringVar(&in.level, "log-level", "", "debug|info|warn|error")

	v := &cobra.Command{Use: "version", Args: cobra.NoArgs, Run: func(*cobra.Command, []string) { in.action = "version" }}
	group := &cobra.Command{Use: "config", RunE: invalid}
	validate := &cobra.Command{Use: "validate", Args: cobra.NoArgs, Run: func(*cobra.Command, []string) { in.action = "validate" }}
	v.Flags().BoolVar(&in.json, "json", false, "JSON")
	validate.Flags().BoolVar(&in.json, "json", false, "JSON")
	validate.Flags().StringVar(&in.path, "config", "", "PATH")
	group.AddCommand(validate)
	root.AddCommand(v, group, in.networkCommand())
	return root
}

func invalid(*cobra.Command, []string) error { return errUsage }

// Run owns one command tree. No operation or renderer exits the process.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	return run(ctx, args, stdout, stderr, network.System())
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer, engine network.Engine) int {
	var in invocation
	cmd, err := in.parse(ctx, args)
	if err == nil && ctx.Err() == nil && (in.action == "validate" || in.isNetwork()) {
		var settings config.Config
		settings, err = in.load(ctx, cmd)
		if err == nil && in.isNetwork() {
			in.options.Provider = settings.Network.PublicIPProvider
			in.options.Timeout = settings.Network.Timeout
			in.report, err = engine.Inspect(ctx, in.options)
		}
	}
	if ctx.Err() != nil {
		err = ctx.Err()
		if errors.Is(context.Cause(ctx), ErrTerminated) {
			err = ErrTerminated
		}
	}
	if err == nil {
		err = in.writeResult(stdout)
		if err == nil {
			if len(in.report.Errors) > 0 {
				in.networkDiagnostics(stderr)
				return 1
			}
			logging.Success(stderr, in.level)
			return 0
		}
	}
	return in.writeError(stdout, stderr, err)
}

func (in *invocation) parse(ctx context.Context, args []string) (*cobra.Command, error) {
	// Cobra registers a hidden completion protocol even when its command is disabled.
	for _, arg := range args {
		if arg == cobra.ShellCompRequestCmd || arg == cobra.ShellCompNoDescRequestCmd {
			return nil, errUsage
		}
	}
	root := in.root()
	root.SetArgs(append([]string{}, args...))
	cmd, err := root.ExecuteContextC(ctx)
	if err != nil || len(cmd.Flags().Args()) != 0 ||
		(cmd.Flags().Changed("lang") && !config.ValidLanguage(in.lang)) ||
		(cmd.Flags().Changed("log-level") && !config.ValidLevel(in.level)) ||
		(cmd.Flags().Changed("config") && in.path == "") {
		return nil, errUsage
	}
	return cmd, nil
}
