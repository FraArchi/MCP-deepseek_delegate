package cli

import (
	"github.com/spf13/cobra"
)

func newProxyCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "proxy",
		Short: "Manage local transparent proxy",
	}
	cmd.AddCommand(newProxyStartCmd(flags))
	return cmd
}
