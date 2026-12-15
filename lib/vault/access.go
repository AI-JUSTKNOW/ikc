package vault

import (
	"context"
	"errors"

	"github.com/foks-proj/go-foks/lib/core"
	proto "github.com/foks-proj/go-foks/proto/lib"
)

// AccessEvent describes a single RPC. Record only identifiers already
// visible to the service. Never pass a request, path, token or error text
// to the logger. Agent and server decisions can differ on a local denial.
type AccessEvent struct {
	Source    string
	Action    string
	Actor     proto.UID
	Workspace proto.PartyID
	Resource  proto.VaultID
	HeadOnly  bool
}

func (e AccessEvent) outcome(err error) string {
	var denied core.PermissionError
	var missing core.NotFoundError
	switch {
	case err == nil && e.HeadOnly:
		return "head_only"
	case err == nil:
		return "allowed"
	case errors.Is(err, ErrExpired):
		return "expired"
	case errors.Is(err, ErrRekey):
		return "rekey_required"
	case errors.Is(err, ErrStale):
		return "stale"
	case errors.Is(err, ErrInvalid):
		return "invalid"
	case errors.Is(err, core.NoActiveUserError{}), errors.As(err, &denied):
		return "denied"
	case errors.As(err, &missing):
		return "not_found"
	default:
		return "failed"
	}
}

// A failed read can occur before the agent sends any vault RPC. Only
// record fixed categories, never error text, device details or counters.
func agentFailureReason(err error) string {
	// ConnectError keeps its cause outside the standard error chain. Inspect
	// it only for connection diagnostics and keep err for the transport fallback.
	var conn core.ConnectError
	cause := err
	for errors.As(cause, &conn) {
		cause = conn.Err
	}

	var rejected core.YubiAuthError
	var locked core.YubiLockedError
	var bus core.YubiBusError
	var card core.YubiError
	var key core.KeyNotFoundError
	var verify core.VerifyError
	var merkle core.MerkleVerifyError
	var pointers core.MerkleBackPointerVerifyError
	var rollback core.MerkleRollbackError
	var signature core.SignatureError
	var box core.BoxError
	var tls core.TLSError
	switch {
	case errors.As(err, &rejected):
		return "pin_rejected"
	case errors.Is(err, core.YubiPINRequredError{}):
		return "pin_required"
	case errors.As(err, &locked):
		return "key_locked"
	case errors.As(err, &bus), errors.As(err, &card):
		return "yubikey"
	case errors.As(err, &key):
		return "key_missing"
	case core.IsAuthError(err):
		return "authentication"
	case errors.As(cause, &tls), core.IsCertVerifyError(cause):
		return "tls"
	case errors.As(err, &verify), errors.As(err, &signature),
		errors.As(err, &merkle), errors.As(err, &pointers), errors.As(err, &rollback):
		return "verification"
	case errors.Is(err, core.DecryptionError{}), errors.As(err, &box):
		return "decryption"
	case errors.Is(cause, context.Canceled):
		return "canceled"
	case errors.Is(cause, context.DeadlineExceeded), errors.Is(cause, core.TimeoutError{}):
		return "timeout"
	case core.IsTransportError(err):
		return "transport"
	default:
		return "other"
	}
}

func (e AccessEvent) Record(log core.ThinLogger, err error) {
	outcome := e.outcome(err)
	fields := []any{"source", e.Source, "action", e.Action, "outcome", outcome}
	if e.Source == "agent" && outcome == "failed" {
		fields = append(fields, "reason", agentFailureReason(err))
	}
	if !e.Actor.IsZero() {
		if actor, err := e.Actor.StringErr(); err == nil {
			fields = append(fields, "actor", actor)
		}
	}
	if e.Workspace.Check() == nil {
		if workspace, err := e.Workspace.StringErr(); err == nil {
			fields = append(fields, "workspace", workspace)
		}
	}
	if e.Resource != (proto.VaultID{}) {
		fields = append(fields, "resource", proto.B62Encode(e.Resource[:]))
	}
	log.Infow("vault_access", fields...)
}
