package cmd

import (
	"github.com/authn-sh/cli/internal/api"
	"github.com/authn-sh/cli/internal/config"
	"github.com/authn-sh/cli/internal/output"
	"github.com/spf13/cobra"
)

type project struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func newProjectsCmd(g *globalFlags) *cobra.Command {
	c := &cobra.Command{Use: "projects", Short: "Manage projects"}
	c.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List projects in the current workspace",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(g.configFile)
			if err != nil {
				return err
			}
			client := api.New(cfg.APIBaseURL(), cfg.SecretKey)
			var resp struct {
				Data []project `json:"data"`
			}
			if err := client.Do(cmd.Context(), "GET", "/v1/projects", nil, nil, &resp); err != nil {
				return err
			}
			rows := make([][]string, 0, len(resp.Data))
			for _, p := range resp.Data {
				rows = append(rows, []string{p.ID, p.Name, p.Slug})
			}
			w := output.NewWriter(cmd.OutOrStdout(), g.output)
			return w.Table([]string{"ID", "NAME", "SLUG"}, rows, resp.Data)
		},
	})
	return c
}
