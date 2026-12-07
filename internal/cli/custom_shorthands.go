// Hand-written (NOT generated). Pins flag shorthands the generator would otherwise move:
// it gives a flag its first letter only while no sibling flag shares it.
package cli

import (
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// pinnedShorthands maps group -> leaf -> flag -> shorthand; "" strips one.
var pinnedShorthands = map[string]map[string]map[string]string{
	"features": {
		"create": {"archived": "a"},
		"update": {"archived": "a"},
	},
	// --is-production / --ignore-warnings (4.0.0) would otherwise cost --id its -i.
	"environments": {
		"create": {"id": "i"},
		"update": {"id": "i"},
	},
	"experiments": {
		"create-snapshot": {"id": "i"},
	},
	// 5.0.0's --value, --allow-*, --ignore-warnings and --skip-hooks would otherwise strip these.
	"config-revisions": {
		"set-schema": {"version-param": "v"},
	},
	"SDK-connections": {
		"create": {"allowed-custom-fields-in-metadata": "a"},
		"update": {"allowed-custom-fields-in-metadata": "a"},
	},
	// -b is the block payload across dashboards (--blocks, --body-param), never --block-id.
	"dashboards": {
		"replace-draft-block": {"body-param": "b"},
		"remove-draft-block":  {"block-id": ""},
	},
	"SDK-webhooks": {
		"create": {"id": "i"},
		"delete": {"id": "i"},
		"update": {"id": "i", "sdk-connections": "s"},
	},
	// A guardrail bypass shouldn't be one keystroke away.
	"feature-revisions": {
		"add-rule":    {"allow-unscoped-rules": ""},
		"update-rule": {"allow-unscoped-rules": ""},
	},
}

func pinShorthands(rootCmd *cobra.Command) {
	for _, group := range rootCmd.Commands() {
		for _, leaf := range group.Commands() {
			pins, ok := pinnedShorthands[group.Name()][leaf.Name()]
			if !ok {
				continue
			}
			// pflag indexes shorthands at registration, so re-register the local flags.
			var flags []*pflag.Flag
			leaf.LocalNonPersistentFlags().VisitAll(func(f *pflag.Flag) {
				if s, ok := pins[f.Name]; ok {
					f.Shorthand = s
				}
				flags = append(flags, f)
			})
			leaf.ResetFlags()
			for _, f := range flags {
				leaf.Flags().AddFlag(f)
			}
		}
	}
}
