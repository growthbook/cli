// Hand-written (NOT generated). Helper for the patched whoami command.
package cli

import (
	"github.com/growthbook/cli/v5/internal/customcfg"
	"github.com/spf13/cobra"
)

// resolvedServerURL reports the server requests will actually go to.
func resolvedServerURL(cmd *cobra.Command) string {
	return customcfg.ResolvedServerURL(cmd)
}
