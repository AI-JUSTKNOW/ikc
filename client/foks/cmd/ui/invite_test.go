package ui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIkcInviteField(t *testing.T) {
	const value = "sample-invitation-marker"
	s := newStateGetInviteCode()
	s.input.SetValue(value)
	require.True(t, s.input.Value() == value)
	view := s.view()
	require.Contains(t, view, "invite code")
	require.False(t, strings.Contains(view, "sample-"), "the invitation appeared in the input field")
	s.acceptedInput = value
	require.Nil(t, s.summary(), "omit the invitation from the signup summary")
}
