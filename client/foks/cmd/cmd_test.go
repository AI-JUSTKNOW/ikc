package cmd

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIkcRetiredGitCLI(t *testing.T) {
	// --help keeps this check local even if a command is registered again.
	err := MainInner([]string{"git", "--help"}, nil)
	require.ErrorContains(t, err, `unknown command "git"`)
	for _, flag := range []string{"--git-timeout", "--git-repack-threshhold"} {
		err := MainInner([]string{flag + "=1", "--help"}, nil)
		require.ErrorContains(t, err, "unknown flag: "+flag)
	}
}
