package cli

import (
	"strings"

	"github.com/spf13/cobra"
)

func (in invocation) isNetwork() bool {
	return in.action == "network.ip" || in.action == "network.interfaces"
}

func (in *invocation) networkCommand() *cobra.Command {
	help := func(*cobra.Command, []string) { in.action = "help"; in.networkHelp = true }
	group := &cobra.Command{Use: "network", Args: cobra.NoArgs, Run: help}
	group.SetHelpFunc(help)
	var local, public, all bool
	ip := &cobra.Command{Use: "ip", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		selected := cmd.Flags().Changed("interface")
		if local && public || all && (local || public) || selected && (public || all || strings.TrimSpace(in.options.Interface) == "") {
			return errUsage
		}
		in.action = "network.ip"
		in.options.Local = !public
		in.options.Public = public || all
		in.options.Inventory = all
		return nil
	}}
	ip.Flags().BoolVar(&local, "local", false, "")
	ip.Flags().BoolVar(&public, "public", false, "")
	ip.Flags().BoolVar(&all, "all", false, "")
	ip.Flags().StringVar(&in.options.Interface, "interface", "", "NAME")
	interfaces := &cobra.Command{Use: "interfaces", Args: cobra.NoArgs, Run: func(*cobra.Command, []string) {
		in.action = "network.interfaces"
		in.options.Local = true
		in.options.Inventory = true
	}}
	for _, cmd := range []*cobra.Command{ip, interfaces} {
		cmd.Flags().BoolVar(&in.json, "json", false, "JSON")
		cmd.Flags().StringVar(&in.path, "config", "", "PATH")
		group.AddCommand(cmd)
	}
	return group
}
