package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"time"

	"github.com/authn-sh/cli/internal/api"
	"github.com/authn-sh/cli/internal/config"
	"github.com/spf13/cobra"
)

type delivery struct {
	ID         string          `json:"id"`
	EndpointID string          `json:"endpoint_id"`
	EventType  string          `json:"event_type"`
	Status     string          `json:"status"`
	StatusCode int             `json:"http_status_code"`
	CreatedAt  int64           `json:"created_at"`
	Payload    json.RawMessage `json:"payload,omitempty"`
}

const tailPollInterval = 2 * time.Second

func newWebhooksCmd(g *globalFlags) *cobra.Command {
	c := &cobra.Command{Use: "webhooks", Short: "Manage webhooks"}
	c.AddCommand(newWebhooksTailCmd(g))
	return c
}

func newWebhooksTailCmd(g *globalFlags) *cobra.Command {
	var endpointID string
	cmd := &cobra.Command{
		Use:   "tail",
		Short: "Tail webhook deliveries (polls every 2s; SSE/long-poll lands later)",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(g.configFile)
			if err != nil {
				return err
			}
			client := api.New(cfg.APIBaseURL(), cfg.SecretKey)
			return tailDeliveries(cmd.Context(), client, cmd.OutOrStdout(), endpointID)
		},
	}
	cmd.Flags().StringVar(&endpointID, "endpoint", "", "filter by webhook endpoint id (whe_…)")
	return cmd
}

func tailDeliveries(ctx context.Context, client *api.Client, out io.Writer, endpointID string) error {
	var since int64
	ticker := time.NewTicker(tailPollInterval)
	defer ticker.Stop()

	for {
		q := url.Values{}
		if endpointID != "" {
			q.Set("endpoint_id", endpointID)
		}
		if since > 0 {
			q.Set("since", strconv.FormatInt(since, 10))
		}
		var resp struct {
			Data []delivery `json:"data"`
		}
		if err := client.Do(ctx, "GET", "/v1/webhooks/deliveries", q, nil, &resp); err != nil {
			return err
		}
		for _, d := range resp.Data {
			ts := time.Unix(d.CreatedAt, 0).Format(time.RFC3339)
			fmt.Fprintf(out, "%s  %s  %s  %s  %d\n", ts, d.ID, d.EventType, d.Status, d.StatusCode)
			if d.CreatedAt > since {
				since = d.CreatedAt
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

