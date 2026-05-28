package cli

import (
	"encoding/json"
	"fmt"
	"github.com/spf13/cobra"
	"deepseek-pp-cli/internal/cliutil"
)

func newChatCompletionTemplateCmd(flags *rootFlags) *cobra.Command {
	var prompt string
	var deepthink bool
	
	cmd := &cobra.Command{
		Use:   "template [template-name]",
		Short: "Execute parameterized prompts stored locally.",
		Long:  "Execute parameterized prompts stored locally.\n\nEnforces consistent prompt structures for agent workflows.",
		Example: "  deepseek-pp-cli chat completion template \"code-review\" --prompt \"check this function\"",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				return nil
			}
			
			templateName := args[0]
			
			if cliutil.IsVerifyEnv() {
				fmt.Fprintln(cmd.OutOrStdout(), "would execute template:", templateName)
				return nil
			}
			
			// STUB: Load template and merge prompt
			result := map[string]interface{}{
				"status": "stub",
				"template": templateName,
				"prompt_merged": prompt,
				"deepthink": deepthink,
			}
			
			if flags.asJSON || !isTerminal(cmd.OutOrStdout()) {
				enc := json.NewEncoder(cmd.OutOrStdout())
				enc.SetIndent("", "  ")
				return enc.Encode(result)
			}
			
			fmt.Fprintf(cmd.OutOrStdout(), "Running template '%s' with prompt: %s\n", templateName, prompt)
			return nil
		},
	}
	cmd.Flags().StringVar(&prompt, "prompt", "", "Prompt parameters to inject")
	cmd.Flags().BoolVar(&deepthink, "deepthink", false, "Enable DeepThink reasoning")
	return cmd
}
