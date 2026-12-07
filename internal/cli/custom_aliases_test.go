package cli

import "testing"

// Fails if a regen renames or drops an aliased flag, or the alias stops resolving.
func TestFlagAliases(t *testing.T) {
	root, err := NewRootCommand()
	if err != nil {
		t.Fatal(err)
	}
	for group, leaves := range flagAliases {
		for leaf, aliases := range leaves {
			cmd, _, err := root.Find([]string{group, leaf})
			if err != nil || cmd.Name() != leaf {
				t.Errorf("`%s %s` not found", group, leaf)
				continue
			}
			for alias, name := range aliases {
				if err := cmd.ParseFlags([]string{"--" + alias, "x"}); err != nil {
					t.Errorf("`%s %s --%s`: %v", group, leaf, alias, err)
					continue
				}
				if f := cmd.Flags().Lookup(name); f == nil || f.Value.String() != "x" {
					t.Errorf("`%s %s --%s` did not set --%s", group, leaf, alias, name)
				}
			}
		}
	}
}
