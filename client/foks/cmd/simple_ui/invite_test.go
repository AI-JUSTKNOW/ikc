package simple_ui

import (
	"bytes"
	"strings"
	"testing"

	"github.com/foks-proj/go-foks/lib/core"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/stretchr/testify/require"
)

func TestIkcInvitePrompt(t *testing.T) {
	const value = "sample-invitation-marker"
	for _, attempt := range []int{0, 1} {
		var screen bytes.Buffer
		input := strings.NewReader("q7zx\r" + value + "\r")
		code, err := readInviteCode(input, &screen, proto.InviteCodeRegime_CodeRequired, attempt)
		require.NoError(t, err)
		require.NotNil(t, code)
		require.True(t, string(*code) == value)
		rendered := strings.ToLower(screen.String())
		require.True(t, strings.Contains(rendered, "invite code"))
		require.True(t, strings.Contains(rendered, "too short"))
		require.False(t, strings.Contains(rendered, "q7zx"), "the invalid code appeared in terminal output")
		require.False(t, strings.Contains(rendered, "sample-"), "the invitation appeared in terminal output")
	}
	var screen bytes.Buffer
	_, err := readInviteCode(strings.NewReader("\r"), &screen, proto.InviteCodeRegime_CodeRequired, 0)
	require.ErrorIs(t, err, core.CancelSignupError{Stage: core.CancelSignupStageWaitList})
}
