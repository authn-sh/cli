package cmd

import (
	"github.com/authn-sh/cli/internal/config"
	"github.com/authn-sh/cli/internal/output"
	"github.com/spf13/cobra"
)

func newWhoamiCmd(g *globalFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Show the workspace, project, environment, and key prefix currently configured",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(g.configFile)
			if err != nil {
				return err
			}
			env := g.envID
			if env == "" {
				env = cfg.DefaultEnv
			}
			pairs := [][2]string{
				{"workspace", cfg.Workspace},
				{"project", cfg.DefaultProject},
				{"environment", env},
				{"api_base", cfg.APIBaseURL()},
				{"secret_key", config.KeyPrefix(cfg.SecretKey)},
			}
			w := output.NewWriter(cmd.OutOrStdout(), g.output)
			return w.KeyValue(pairs)
		},
	}
}
