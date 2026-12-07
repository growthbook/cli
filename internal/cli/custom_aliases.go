// Hand-written (NOT generated). Adds long-flag aliases for awkward spec-derived names.
package cli

import (
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// flagAliases maps group -> leaf -> alias -> flag.
var flagAliases = map[string]map[string]map[string]string{
	// The spec's query param is literally `q`, and -q is already --jq.
	"meta": {
		"search-docs": {"query": "q"},
	},
}

func addFlagAliases(rootCmd *cobra.Command) {
	for _, group := range rootCmd.Commands() {
		for _, leaf := range group.Commands() {
			aliases, ok := flagAliases[group.Name()][leaf.Name()]
			if !ok {
				continue
			}
			for alias, name := range aliases {
				if f := leaf.Flags().Lookup(name); f != nil {
					f.Usage += " (alias: --" + alias + ")"
				}
			}
			leaf.Flags().SetNormalizeFunc(func(_ *pflag.FlagSet, name string) pflag.NormalizedName {
				if target, ok := aliases[name]; ok {
					return pflag.NormalizedName(target)
				}
				return pflag.NormalizedName(name)
			})
		}
	}
}
