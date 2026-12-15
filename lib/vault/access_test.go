package vault

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/foks-proj/go-foks/lib/core"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestIkcVaultAgentFailureLog(t *testing.T) {
	logger, observed := observer.New(zap.InfoLevel)
	log := zap.New(logger).Sugar()
	event := AccessEvent{Source: "agent", Action: "read_at"}
	for _, tc := range []struct {
		err    error
		reason string
	}{
		{core.YubiAuthError{Retries: 2}, "pin_rejected"},
		{core.YubiAuthError{}, "pin_rejected"},
		{core.YubiPINRequredError{}, "pin_required"},
		{core.YubiLockedError{}, "key_locked"},
		{core.YubiBusError{Err: errors.New("sensitive reader name")}, "yubikey"},
		{core.YubiError("sensitive device details"), "yubikey"},
		{core.KeyNotFoundError{Which: "sensitive identifier"}, "key_missing"},
		{core.AuthError{}, "authentication"},
		{core.TLSError("sensitive certificate"), "tls"},
		{core.VerifyError("sensitive signature"), "verification"},
		{core.MerkleVerifyError("sensitive root"), "verification"},
		{core.MerkleBackPointerVerifyError{Msg: "sensitive history", Epno: 9}, "verification"},
		{core.MerkleRollbackError{Have: 11, Saw: 10}, "verification"},
		{core.DecryptionError{}, "decryption"},
		{io.ErrUnexpectedEOF, "transport"},
		{context.DeadlineExceeded, "timeout"},
		{core.TimeoutError{}, "timeout"},
		{context.Canceled, "canceled"},
		{core.NewConnectError("sensitive host", context.DeadlineExceeded), "timeout"},
		{core.NewConnectError("sensitive host", core.NewConnectError("dial", core.TimeoutError{})), "timeout"},
		{core.NewConnectError("sensitive host", fmt.Errorf("dial: %w", context.Canceled)), "canceled"},
		{core.NewConnectError("sensitive host", x509.UnknownAuthorityError{}), "tls"},
		{core.NewConnectError("sensitive host", core.TLSError("sensitive certificate")), "tls"},
		{core.NewConnectError("sensitive host", io.ErrUnexpectedEOF), "transport"},
		{core.NewConnectError("sensitive host", errors.New("certificate timeout")), "transport"},
		{errors.New("pin rejected"), "other"},
	} {
		event.Record(log, fmt.Errorf("sensitive path: %w", tc.err))
		rows := observed.TakeAll()
		require.Len(t, rows, 1)
		require.Equal(t, "vault_access", rows[0].Message)
		require.Equal(t, map[string]any{
			"source": "agent", "action": "read_at", "outcome": "failed", "reason": tc.reason,
		}, rows[0].ContextMap())
	}
	for _, tc := range []struct {
		err     error
		outcome string
	}{{nil, "allowed"}, {ErrStale, "stale"}, {ErrDenied, "denied"}} {
		event.Record(log, tc.err)
		rows := observed.TakeAll()
		require.Len(t, rows, 1)
		require.Equal(t, map[string]any{
			"source": "agent", "action": "read_at", "outcome": tc.outcome,
		}, rows[0].ContextMap())
	}
}

func TestIkcVaultAccessLog(t *testing.T) {
	logger, observed := observer.New(zap.InfoLevel)
	log := zap.New(logger).Sugar()
	uid := core.RandomUID()
	actor, err := uid.StringErr()
	require.NoError(t, err)
	workspace := core.RandomUID().ToPartyID()
	id, err := workspace.StringErr()
	require.NoError(t, err)
	event := AccessEvent{Source: "server", Actor: uid, Workspace: workspace, Action: "read", Resource: proto.VaultID{3}}
	for _, tc := range []struct {
		err  error
		want string
	}{
		{nil, "allowed"}, {ErrDenied, "denied"}, {ErrRekey, "rekey_required"},
		{ErrExpired, "expired"}, {ErrInvalid, "invalid"}, {ErrStale, "stale"},
		{fmt.Errorf("secret path: %w", ErrDenied), "denied"},
		{errors.New("sensitive diagnostic"), "failed"},
	} {
		event.Record(log, tc.err)
		rows := observed.TakeAll()
		require.Len(t, rows, 1)
		require.Equal(t, "vault_access", rows[0].Message)
		require.Equal(t, map[string]any{
			"source": "server", "action": "read", "actor": actor, "workspace": id,
			"resource": proto.B62Encode(event.Resource[:]), "outcome": tc.want,
		}, rows[0].ContextMap())
	}
	event = AccessEvent{Source: "server", Action: "describe", HeadOnly: true}
	event.Record(log, nil)
	require.Equal(t, map[string]any{"source": "server", "action": "describe", "outcome": "head_only"}, observed.All()[0].ContextMap())
}
