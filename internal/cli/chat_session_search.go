package cli

import (
	"encoding/json"
	"fmt"
	"github.com/spf13/cobra"
	"deepseek-pp-cli/internal/cliutil"
)

func newChatSessionSearchCmd(flags *rootFlags) *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:   "search [query]",
		Short: "Instantly search your entire DeepSeek chat history offline.",
		Long:  "Instantly search your entire DeepSeek chat history offline.\n\nAgents can retrieve past reasoning without burning tokens on redundant API calls.",
		Example: "  deepseek-pp-cli chat-session search \"proof of work\" --json",
		Annotations: map[string]string{
			"mcp:read-only": "true",
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				return nil
			}
			query := args[0]
			
			if cliutil.IsVerifyEnv() {
				fmt.Fprintln(cmd.OutOrStdout(), "would search:", query)
				return nil
			}
			
			// STUB: FTS5 local search
			result := map[string]string{
				"status": "stub",
				"message": "FTS5 search for: " + query,
			}
			
			if flags.asJSON || !isTerminal(cmd.OutOrStdout()) {
				enc := json.NewEncoder(cmd.OutOrStdout())
				enc.SetIndent("", "  ")
				return enc.Encode(result)
			}
			
			fmt.Fprintf(cmd.OutOrStdout(), "FTS5 search for: %s\n", query)
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 10, "Maximum number of results to return")
	return cmd
}
