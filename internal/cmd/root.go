package cmd

import (
	"github.com/spf13/cobra"
)

type globalFlags struct {
	output     string
	configFile string
	envID      string
}

func NewRoot() *cobra.Command {
	g := &globalFlags{}
	root := &cobra.Command{
		Use:           "authn",
		Short:         "authn.sh developer CLI",
		Long:          "The authn.sh developer CLI — log in to a workspace, list projects/environments/keys, tail webhook deliveries.",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.PersistentFlags().StringVarP(&g.output, "output", "o", "table", "output format: table | json")
	root.PersistentFlags().StringVar(&g.configFile, "config", "", "path to config file (default: $XDG_CONFIG_HOME/authn/config.json)")
	root.PersistentFlags().StringVar(&g.envID, "env", "", "environment id (env_…); falls back to default-env from config")

	root.AddCommand(
		newVersionCmd(),
		newWhoamiCmd(g),
		newConfigCmd(g),
		newProjectsCmd(g),
		newEnvironmentsCmd(g),
		newKeysCmd(g),
		newWebhooksCmd(g),
	)
	return root
}
