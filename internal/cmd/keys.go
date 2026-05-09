package cmd

import (
	"errors"
	"net/url"

	"github.com/authn-sh/cli/internal/api"
	"github.com/authn-sh/cli/internal/config"
	"github.com/authn-sh/cli/internal/output"
	"github.com/spf13/cobra"
)

type apiKey struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Prefix        string `json:"prefix"`
	EnvironmentID string `json:"environment_id"`
	CreatedAt     int64  `json:"created_at"`
}

func newKeysCmd(g *globalFlags) *cobra.Command {
	c := &cobra.Command{Use: "keys", Short: "Manage API keys"}
	c.AddCommand(newKeysListCmd(g), newKeysRotateCmd(g))
	return c
}

func newKeysListCmd(g *globalFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List API keys for an environment",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(g.configFile)
			if err != nil {
				return err
			}
			env := g.envID
			if env == "" {
				env = cfg.DefaultEnv
			}
			if env == "" {
				return errors.New("--env is required (or set default-env via `authn config set default-env env_…`)")
			}
			client := api.New(cfg.APIBaseURL(), cfg.SecretKey)
			q := url.Values{"environment_id": []string{env}}
			var resp struct {
				Data []apiKey `json:"data"`
			}
			if err := client.Do(cmd.Context(), "GET", "/v1/api_keys", q, nil, &resp); err != nil {
				return err
			}
			rows := make([][]string, 0, len(resp.Data))
			for _, k := range resp.Data {
				rows = append(rows, []string{k.ID, k.Name, k.Prefix, k.EnvironmentID})
			}
			w := output.NewWriter(cmd.OutOrStdout(), g.output)
			return w.Table([]string{"ID", "NAME", "PREFIX", "ENVIRONMENT"}, rows, resp.Data)
		},
	}
}

func newKeysRotateCmd(g *globalFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "rotate <api-key-id>",
		Short: "Rotate an API key",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(g.configFile)
			if err != nil {
				return err
			}
			client := api.New(cfg.APIBaseURL(), cfg.SecretKey)
			var resp apiKey
			if err := client.Do(cmd.Context(), "POST", "/v1/api_keys/"+args[0]+"/rotate", nil, nil, &resp); err != nil {
				return err
			}
			w := output.NewWriter(cmd.OutOrStdout(), g.output)
			return w.KeyValue([][2]string{
				{"id", resp.ID},
				{"name", resp.Name},
				{"prefix", resp.Prefix},
				{"environment_id", resp.EnvironmentID},
			})
		},
	}
}
