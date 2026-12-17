package core

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestZZScratchSliceValues(t *testing.T) {
	type cfg struct {
		Items []string `flag:"items" values:"a,b" help:"Items"`
	}
	registry, err := NewFlagRegistry(cfg{})
	t.Logf("NewFlagRegistry err: %v", err)
	if err != nil {
		return
	}

	cmd := &cobra.Command{Use: "test"}
	if err := registry.RegisterFlags(cmd); err != nil {
		t.Fatalf("register: %v", err)
	}

	f := cmd.Flags().Lookup("items")
	t.Logf("usage: %q default: %q", f.Usage, f.DefValue)

	for _, v := range []string{"a", "a,b"} {
		cmd2 := &cobra.Command{Use: "test"}
		reg2, _ := NewFlagRegistry(cfg{})
		if err := reg2.RegisterFlags(cmd2); err != nil {
			t.Fatalf("register: %v", err)
		}
		if err := cmd2.Flags().Set("items", v); err != nil {
			t.Fatalf("set %q: %v", v, err)
		}
		t.Logf("set %q -> flag.Value.String()=%q, ValidateFlags err: %v", v, cmd2.Flags().Lookup("items").Value.String(), reg2.ValidateFlags(cmd2))
	}

	in := cfg{Items: []string{"a"}}
	t.Logf("ValidateConfig {a}: %v", ValidateConfig(&in))
	in2 := cfg{Items: []string{"zzz"}}
	t.Logf("ValidateConfig {zzz}: %v", ValidateConfig(&in2))

	type cfgDef struct {
		Items []string `flag:"items" values:"a,b" default:"a" help:"Items"`
	}
	_, err = NewFlagRegistry(cfgDef{})
	t.Logf("NewFlagRegistry (slice default a) err: %v", err)
}
