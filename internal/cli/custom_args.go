// Hand-written (NOT generated). Rejects stray positional arguments on generated commands.
package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Generated commands declare no Args, so cobra silently drops extras: `--archived false`
// sends archived=true, and `<group> <removed-leaf>` prints help and exits 0.
func rejectPositionalArgs(cmd *cobra.Command) {
	for _, c := range cmd.Commands() {
		if c.Runnable() && c.Args == nil {
			c.Args = noPositionalArgs
		}
		rejectPositionalArgs(c)
	}
}

func noPositionalArgs(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	if cmd.HasSubCommands() {
		return fmt.Errorf("unknown command %q for %q", args[0], cmd.CommandPath())
	}
	if args[0] == "true" || args[0] == "false" {
		return fmt.Errorf("unexpected argument %q for %q: set a boolean flag with --flag=%s", args[0], cmd.CommandPath(), args[0])
	}
	return fmt.Errorf("unexpected argument %q for %q", args[0], cmd.CommandPath())
}
