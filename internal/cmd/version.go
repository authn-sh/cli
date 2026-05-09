package cmd

import (
	"fmt"
	"runtime"

	"github.com/authn-sh/cli/internal/version"
	"github.com/spf13/cobra"
)

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version, commit, and Go version",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintf(cmd.OutOrStdout(), "authn %s (%s) built %s with %s\n",
				version.Version, version.Commit, version.Date, runtime.Version())
			return nil
		},
	}
}
