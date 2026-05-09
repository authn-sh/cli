package cmd

import (
	"errors"

	"github.com/authn-sh/cli/internal/api"
	"github.com/authn-sh/cli/internal/config"
	"github.com/authn-sh/cli/internal/output"
	"github.com/spf13/cobra"
)

type environment struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

func newEnvironmentsCmd(g *globalFlags) *cobra.Command {
	var projectID string
	c := &cobra.Command{Use: "environments", Short: "Manage environments"}
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List environments in a project",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(g.configFile)
			if err != nil {
				return err
			}
			pid := projectID
			if pid == "" {
				pid = cfg.DefaultProject
			}
			if pid == "" {
				return errors.New("--project is required (or set default-project via `authn config set default-project prj_…`)")
			}
			client := api.New(cfg.APIBaseURL(), cfg.SecretKey)
			var resp struct {
				Data []environment `json:"data"`
			}
			if err := client.Do(cmd.Context(), "GET", "/v1/projects/"+pid+"/environments", nil, nil, &resp); err != nil {
				return err
			}
			rows := make([][]string, 0, len(resp.Data))
			for _, e := range resp.Data {
				rows = append(rows, []string{e.ID, e.Name, e.Kind})
			}
			w := output.NewWriter(cmd.OutOrStdout(), g.output)
			return w.Table([]string{"ID", "NAME", "KIND"}, rows, resp.Data)
		},
	}
	listCmd.Flags().StringVar(&projectID, "project", "", "project id (prj_…); falls back to default-project")
	c.AddCommand(listCmd)
	return c
}
