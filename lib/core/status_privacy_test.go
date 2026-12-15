package core

import (
	"bytes"
	"testing"

	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/stretchr/testify/require"
)

// The server uses the outstanding checkout identifier locally. The public
// protocol reports only that the session exists.
func TestIkcPrivateSessionStatus(t *testing.T) {
	const marker = "synthetic-checkout-reference"
	in := StripeSessionExistsError{Id: marker}
	status := ErrorToStatus(in)
	code, err := status.GetSc()
	require.NoError(t, err)
	require.Equal(t, proto.StatusCode_STRIPE_SESSION_EXISTS_ERROR, code)
	encoded, err := EncodeToBytes(&status)
	require.NoError(t, err)
	require.False(t, bytes.Contains(encoded, []byte(marker)))
	require.Equal(t, StripeSessionExistsError{}, StatusToError(status))
	require.NotContains(t, in.Error(), marker)
}
