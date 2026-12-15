package libclient

import (
	"context"
	"slices"
	"time"

	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/lib/vault"
	"github.com/foks-proj/go-foks/proto/lcl"
	proto "github.com/foks-proj/go-foks/proto/lib"
)

const (
	vaultLifetime  = 5 * time.Minute
	ErrVaultLocked = core.PermissionError("use vault unlock for this workspace with your daily YubiKey")
)

// This is an admission check in the local agent. It holds no secret or
// server credential. Each request still needs an authorized identity.
type vaultWindow struct {
	workspace proto.FQParty
	device    proto.EntityID
	start     time.Time
	ready     bool
}

// The caller holds userMu. A switch clears both live and pending sessions.
func (g *GlobalContext) setCurrentUserLocked(u *UserContext) {
	if u != g.curr || u == nil {
		g.vaultWindow = nil
	}
	g.curr = u
}

func (g *GlobalContext) LockVault() {
	g.userMu.Lock()
	defer g.userMu.Unlock()
	g.vaultWindow = nil
}

// VaultAccessGuard binds a request to the current unlock. A later unlock
// must not resume a request that was waiting on the card or the network.
func (g *GlobalContext) VaultAccessGuard(ctx context.Context, u *UserContext, workspace proto.FQParty) func() error {
	g.userMu.RLock()
	window := g.vaultWindow
	g.userMu.RUnlock()
	return func() error {
		return g.requireVaultAccess(ctx, u, workspace, window)
	}
}

func (g *GlobalContext) requireVaultAccess(ctx context.Context, u *UserContext, workspace proto.FQParty, initial *vaultWindow) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if u == nil || !u.HostID().Eq(workspace.Host) {
		return vault.ErrDenied
	}
	if err := u.AssertUnlocked(ctx); err != nil {
		return err
	}
	info := u.UserInfo()
	now := g.Now()
	g.userMu.Lock()
	defer g.userMu.Unlock()
	if g.curr != u {
		return vault.ErrDenied
	}
	if info.YubiInfo == nil {
		return nil
	}
	w := g.vaultWindow
	if w == nil || w != initial || !w.ready {
		return ErrVaultLocked
	}
	if now.Before(w.start) || now.Sub(w.start) >= vaultLifetime || !w.device.Eq(info.Key) {
		g.vaultWindow = nil
		return ErrVaultLocked
	}
	if !w.workspace.Eq(workspace) {
		return ErrVaultLocked
	}
	return nil
}

// UnlockVault requires a fresh proof with the registered daily key. The
// agent creates the nonce and never accepts a caller-supplied signature.
func (m MetaContext) UnlockVault(target lcl.VaultTarget) (proto.Time, error) {
	g := m.G()
	u, err := m.ActiveConnectedUser(&ACUOpts{AssertUnlocked: true})
	if err != nil {
		return 0, err
	}
	info := u.UserInfo()
	if !info.Fqu.Eq(target.Actor) || target.Workspace.Check() != nil {
		return 0, vault.ErrDenied
	}
	if info.YubiInfo == nil {
		return 0, core.BadArgsError("vault sessions require a YubiKey account")
	}
	device, err := u.Devkey(m.Ctx())
	if err != nil {
		return 0, err
	}
	if !info.YubiInfo.Key.Id.EntityID().Eq(info.Key) {
		return 0, vault.ErrDenied
	}
	pub, err := core.ImportEntityPublic(info.Key)
	if err != nil {
		return 0, err
	}
	w := &vaultWindow{
		workspace: proto.FQParty{Host: info.Fqu.HostID, Party: slices.Clone(target.Workspace)},
		device:    slices.Clone(info.Key), start: g.Now(),
	}
	proof := lcl.VaultUnlockChallenge{Target: target, Expires: proto.ExportTime(w.start.Add(vaultLifetime))}
	if err := core.RandomFill(proof.Nonce[:]); err != nil {
		return 0, err
	}
	g.userMu.Lock()
	if g.curr != u {
		g.userMu.Unlock()
		return 0, vault.ErrDenied
	}
	g.vaultWindow = w
	g.userMu.Unlock()
	sig, err := device.Sign(&proof)
	if err != nil {
		return 0, err
	}
	if err := pub.Verify(*sig, &proof); err != nil {
		return 0, err
	}
	if err := u.AssertUnlocked(m.Ctx()); err != nil {
		return 0, err
	}
	now := g.Now()
	g.userMu.Lock()
	defer g.userMu.Unlock()
	if g.curr != u || g.vaultWindow != w || now.Before(w.start) || now.Sub(w.start) >= vaultLifetime {
		return 0, ErrVaultLocked
	}
	w.ready = true
	return proof.Expires, nil
}
