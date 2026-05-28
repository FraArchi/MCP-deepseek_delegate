package cli

import (
	"github.com/spf13/cobra"
)

func newChatSessionCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "chat-session",
		Short: "Operations on create",
	}
	cmd.AddCommand(newChatSessionSearchCmd(flags))
	// Re-attach the promoted command
	cmd.AddCommand(newChatSessionPromotedCmd(flags))
	return cmd
}
