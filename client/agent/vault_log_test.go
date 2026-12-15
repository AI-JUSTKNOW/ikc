package agent

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/proto/lcl"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/foks-proj/go-foks/proto/rem"
	"github.com/foks-proj/go-snowpack-rpc/rpc"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

// Both RPCs must reject an unconfirmed grant before opening the vault.
func TestIkcGrantConfirmation(t *testing.T) {
	m, cleanup := setupTestAgent(t)
	defer cleanup()
	c := AgentConn{g: m.G()}
	require.ErrorContains(t, c.ClientVaultGrant(t.Context(), lcl.ClientVaultGrantArg{}), "owner confirmation required")
	require.ErrorContains(t, c.ClientVaultApply(t.Context(), lcl.ClientVaultApplyArg{}), "owner confirmation required")
}

// Send an in-memory marker through the same transport as a CLI write.
// The agent has no active account and must not persist the request.
func TestIkcLocalTrace(t *testing.T) {
	t.Setenv("FOKS_RPC_LOG_OPTS", "fsvc")
	m, cleanup := setupTestAgent(t)
	defer cleanup()
	logger, observed := observer.New(zap.DebugLevel)
	m.G().SetLog(zap.New(logger))
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		NewAgentConn(&Agent{}, server).Serve(m)
	}()
	xp := rpc.NewTransport(t.Context(), client, rpc.NewSimpleLogFactory(rpc.NilLogOutput{}, nil),
		nil, rem.RegMakeGenericErrorWrapper(core.ErrorToStatus), core.RpcMaxSz)
	cli := libclient.NewRpcTypedClient[lcl.VaultClient](m, rpc.NewClient(xp, nil, nil))
	marker := proto.VaultPlaintext(core.RandomBase62String(40))
	err := cli.ClientVaultWrite(t.Context(), lcl.ClientVaultWriteArg{Path: "/test/trace", Value: marker})
	require.ErrorIs(t, err, core.NoActiveUserError{})
	require.NoError(t, client.Close())
	<-done
	var traced, body, frame, response bool
	var decisions int
	for _, event := range observed.All() {
		fields := event.ContextMap()
		if event.Message == "vault_access" {
			decisions++
			require.Equal(t, "agent", fields["source"])
			require.Equal(t, "update", fields["action"])
			require.Equal(t, "denied", fields["outcome"])
			require.NotContains(t, fmt.Sprint(fields), "/test/trace")
			require.False(t, strings.Contains(fmt.Sprint(fields), string(marker)))
		}
		if event.Message == "trace" && fields["which"] == "serve" {
			traced = true
		}
		_, hasReply := fields["res"]
		response = response || hasReply
		for _, field := range []string{"arg", "res", "result"} {
			if v, ok := fields[field].(string); ok {
				raw, _ := base64.StdEncoding.DecodeString(v)
				body = body || bytes.Contains(raw, marker)
			}
		}
		frame = frame || strings.Contains(event.Message, hex.EncodeToString(marker))
	}
	require.True(t, traced, "the call should be visible in the trace")
	require.Equal(t, 1, decisions)
	require.False(t, body || frame, "trace contains the test marker in an argument (%t) or raw frame (%t)", body, frame)
	require.False(t, response, "trace includes the response body")
}
