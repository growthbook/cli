package cli

import (
	"strings"
	"testing"
)

func TestRejectPositionalArgs(t *testing.T) {
	root, err := NewRootCommand()
	if err != nil {
		t.Fatal(err)
	}
	cmd, _, err := root.Find([]string{"experiments", "list"})
	if err != nil || cmd.Name() != "list" {
		t.Fatalf("`experiments list` not found: %v", err)
	}
	if err := cmd.ValidateArgs(nil); err != nil {
		t.Errorf("no args: %v", err)
	}
	if err := cmd.ValidateArgs([]string{"false"}); err == nil || !strings.Contains(err.Error(), "--flag=false") {
		t.Errorf("`--archived false` must be rejected with a hint, got %v", err)
	}
	group, _, _ := root.Find([]string{"experiments"})
	if err := group.ValidateArgs([]string{"bogus"}); err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Errorf("`experiments bogus` must be rejected as an unknown command, got %v", err)
	}
	// profiles subcommands declare their own Args and must keep them.
	if cmd, _, _ := root.Find([]string{"profiles", "use"}); cmd.ValidateArgs([]string{"dev"}) != nil {
		t.Errorf("`profiles use dev` rejected")
	}
}
