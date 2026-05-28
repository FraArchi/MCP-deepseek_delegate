package cli

import (
	"deepseek-pp-cli/internal/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/spf13/cobra"
)

func newServeMCPCmd(rootCmd *cobra.Command) *cobra.Command {
	return &cobra.Command{
		Use:   "serve-mcp",
		Short: "Start the MCP server on stdio",
		RunE: func(cmd *cobra.Command, args []string) error {
			s := server.NewMCPServer(
				"deepseek-cli",
				"1.0.0",
			)
			mcp.RegisterTools(s, rootCmd)
			return server.ServeStdio(s)
		},
	}
}
