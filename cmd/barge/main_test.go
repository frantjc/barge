package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestDebugFlag checks that Helm's --debug doesn't replace barge's own on the
// subcommands that take Helm's flags.
func TestDebugFlag(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{{"copy"}, {"sync"}} {
		cmd, _, err := newBarge().Find(args)
		require.NoError(t, err)

		require.Nil(t, cmd.LocalFlags().Lookup("debug"), "%s has its own --debug", cmd.Name())

		debug := cmd.InheritedFlags().Lookup("debug")
		require.NotNil(t, debug, "%s doesn't inherit --debug", cmd.Name())
		require.Equal(t, "d", debug.Shorthand)
	}
}
