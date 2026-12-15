package agent

import (
	"context"
	"slices"

	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/client/libvault"
	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/lib/vault"
	"github.com/foks-proj/go-foks/proto/lcl"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/foks-proj/go-foks/proto/rem"
)

var _ lcl.VaultInterface = (*AgentConn)(nil)

func (c *AgentConn) ClientVaultIdentity(ctx context.Context) (proto.FQUser, error) {
	au := c.MetaContext(ctx).G().ActiveUser()
	if au == nil {
		return proto.FQUser{}, core.NoActiveUserError{}
	}
	return au.FQU(), nil
}

func (c *AgentConn) ClientVaultUnlock(ctx context.Context, target lcl.VaultTarget) (proto.Time, error) {
	m := c.MetaContext(ctx)
	if m.G().Cfg().Standalone() {
		return 0, core.BadArgsError("use a running agent for vault sessions")
	}
	return m.UnlockVault(target)
}

func (c *AgentConn) ClientVaultLock(ctx context.Context, actor proto.FQUser) error {
	m := c.MetaContext(ctx)
	u := m.G().ActiveUser()
	if u == nil || !u.FQU().Eq(actor) {
		return vault.ErrDenied
	}
	if u.UserInfo().YubiInfo == nil {
		return core.BadArgsError("vault sessions require a YubiKey account")
	}
	m.G().LockVault()
	return nil
}

// Viewing a FOKS identity is an explicit, separate operation. Granting
// vault access never changes the host's identity visibility settings.
func (c *AgentConn) ClientVaultView(ctx context.Context, arg lcl.ClientVaultViewArg) error {
	m := c.MetaContext(ctx)
	au := m.G().ActiveUser()
	if au == nil || !au.FQU().Eq(arg.Actor) || arg.Viewer.Check() != nil {
		return vault.ErrDenied
	}
	guard := m.G().VaultAccessGuard(ctx, au, arg.Actor.FQParty())
	if err := guard(); err != nil {
		return err
	}
	owner, err := au.Role().Eq(proto.OwnerRole)
	if err != nil || !owner {
		return vault.ErrDenied
	}
	cli, err := au.UserClient(m)
	if err != nil {
		return err
	}
	if err := guard(); err != nil {
		return err
	}
	_, err = cli.GrantLocalViewPermissionForUser(ctx, rem.GrantLocalViewPermissionPayload{
		Viewee: arg.Actor.Uid.ToPartyID(), Viewer: arg.Viewer,
	})
	return err
}

func (c *AgentConn) openVault(ctx context.Context, target lcl.VaultTarget) (libclient.MetaContext, *libvault.Client, error) {
	m := c.MetaContext(ctx)
	id := proto.FQParty{Host: target.Actor.HostID, Party: target.Workspace}
	client, err := libvault.Open(m, id)
	if err != nil {
		return m, nil, err
	}
	if !client.Account().Eq(target.Actor) {
		return m, nil, vault.ErrDenied
	}
	return m, client, nil
}

// Capture the authenticated account at entry. The target actor in the
// request is a precondition and can differ from the current account.
func (c *AgentConn) auditVault(ctx context.Context, target lcl.VaultTarget, action string) func(*error) {
	m := c.MetaContext(ctx)
	event := vault.AccessEvent{Source: "agent", Action: action, Workspace: target.Workspace}
	if user := m.G().ActiveUser(); user != nil {
		event.Actor = user.FQU().Uid
	}
	return func(err *error) { event.Record(m, *err) }
}

func (c *AgentConn) ClientVaultGet(ctx context.Context, arg lcl.ClientVaultGetArg) (res proto.VaultPlaintext, err error) {
	defer c.auditVault(ctx, arg.Target, "read")(&err)
	m, client, err := c.openVault(ctx, arg.Target)
	if err != nil {
		return nil, err
	}
	return client.Read(m, arg.Path)
}

func (c *AgentConn) ClientVaultCheckpoint(ctx context.Context, arg lcl.ClientVaultCheckpointArg) (res proto.StdHash, err error) {
	defer c.auditVault(ctx, arg.Target, "checkpoint")(&err)
	m, client, err := c.openVault(ctx, arg.Target)
	if err != nil {
		return proto.StdHash{}, err
	}
	return client.Checkpoint(m, arg.Path)
}

func (c *AgentConn) ClientVaultGetAt(ctx context.Context, arg lcl.ClientVaultGetAtArg) (res proto.VaultPlaintext, err error) {
	defer c.auditVault(ctx, arg.Target, "read_at")(&err)
	m, client, err := c.openVault(ctx, arg.Target)
	if err != nil {
		return nil, err
	}
	return client.ReadAt(m, arg.Path, arg.Checkpoint)
}

func (c *AgentConn) ClientVaultList(ctx context.Context, arg lcl.ClientVaultListArg) (res []proto.KVPath, err error) {
	defer c.auditVault(ctx, arg.Target, "list")(&err)
	m, client, err := c.openVault(ctx, arg.Target)
	if err != nil {
		return nil, err
	}
	return client.List(m, arg.Folder)
}

func (c *AgentConn) ClientVaultExport(ctx context.Context, arg lcl.ClientVaultExportArg) (res []lcl.VaultExportEntry, err error) {
	defer c.auditVault(ctx, arg.Target, "export")(&err)
	m, client, err := c.openVault(ctx, arg.Target)
	if err != nil {
		return nil, err
	}
	return client.Export(m, arg.Folder)
}

func (c *AgentConn) ClientVaultExportAt(ctx context.Context, arg lcl.ClientVaultExportAtArg) (res []lcl.VaultExportEntry, err error) {
	defer c.auditVault(ctx, arg.Target, "export_at")(&err)
	m, client, err := c.openVault(ctx, arg.Target)
	if err != nil {
		return nil, err
	}
	return client.ExportAt(m, arg.Folder, arg.Checkpoint)
}

func (c *AgentConn) ClientVaultExportCheckpoint(ctx context.Context, arg lcl.ClientVaultExportCheckpointArg) (res proto.StdHash, err error) {
	defer c.auditVault(ctx, arg.Target, "export_checkpoint")(&err)
	m, client, err := c.openVault(ctx, arg.Target)
	if err != nil {
		return proto.StdHash{}, err
	}
	return client.ExportCheckpoint(m, arg.Folder)
}

func (c *AgentConn) editVault(ctx context.Context, target lcl.VaultTarget,
	change func(*libvault.Edit) error,
) error {
	m, client, err := c.openVault(ctx, target)
	if err != nil {
		return err
	}
	edit, err := client.Begin(m)
	if err != nil {
		return err
	}
	if err := change(edit); err != nil {
		return err
	}
	return edit.Commit(m)
}

func (c *AgentConn) ClientVaultWrite(ctx context.Context, arg lcl.ClientVaultWriteArg) (err error) {
	defer c.auditVault(ctx, arg.Target, core.Sel(arg.Create, "create", "update"))(&err)
	if len(arg.Value) > vault.MaxSnapshotBytes {
		return vault.ErrInvalid
	}
	if arg.Create {
		return c.editVault(ctx, arg.Target, func(edit *libvault.Edit) error {
			if _, ok := edit.Secrets[arg.Path]; ok {
				return core.KVExistsError{}
			}
			edit.Secrets[arg.Path] = arg.Value
			return nil
		})
	}
	m, client, err := c.openVault(ctx, arg.Target)
	if err != nil {
		return err
	}
	return client.Update(m, arg.Path, arg.Value)
}

func (c *AgentConn) ClientVaultRemove(ctx context.Context, arg lcl.ClientVaultRemoveArg) (err error) {
	defer c.auditVault(ctx, arg.Target, "delete")(&err)
	return c.editVault(ctx, arg.Target, func(edit *libvault.Edit) error {
		if _, ok := edit.Secrets[arg.Path]; !ok {
			return core.NotFoundError("vault secret")
		}
		delete(edit.Secrets, arg.Path)
		// A newly created secret at this name must not inherit an old
		// exact grant. Folder grants remain separate owner decisions.
		edit.Rules = slices.DeleteFunc(edit.Rules, func(r proto.VaultRule) bool {
			return !r.Folder && r.Path == arg.Path
		})
		return nil
	})
}

func (c *AgentConn) ClientVaultGrant(ctx context.Context, arg lcl.ClientVaultGrantArg) (err error) {
	defer c.auditVault(ctx, arg.Target, "grant")(&err)
	// The legacy RPC has no field for the owner's reviewed preview.
	return libvault.ErrGrantConfirmation
}

func (c *AgentConn) ClientVaultPreview(ctx context.Context, arg lcl.ClientVaultPreviewArg) (res lcl.VaultGrantPreview, err error) {
	defer c.auditVault(ctx, arg.Target, "preview")(&err)
	m, client, err := c.openVault(ctx, arg.Target)
	if err != nil {
		return lcl.VaultGrantPreview{}, err
	}
	return client.PreviewGrant(m, arg.Rule)
}

func (c *AgentConn) ClientVaultApply(ctx context.Context, arg lcl.ClientVaultApplyArg) (err error) {
	defer c.auditVault(ctx, arg.Target, "grant")(&err)
	if arg.Expected == nil {
		return libvault.ErrGrantConfirmation
	}
	m, client, err := c.openVault(ctx, arg.Target)
	if err != nil {
		return err
	}
	return client.Grant(m, arg.Rule, arg.Expected)
}

func (c *AgentConn) ClientVaultRevoke(ctx context.Context, arg lcl.ClientVaultRevokeArg) (err error) {
	defer c.auditVault(ctx, arg.Target, "revoke")(&err)
	return c.editVault(ctx, arg.Target, func(edit *libvault.Edit) error {
		n := len(edit.Rules)
		edit.Rules = slices.DeleteFunc(edit.Rules, func(r proto.VaultRule) bool {
			return r.Recipient.Uid.Eq(arg.Recipient) && r.Path == arg.Path
		})
		if len(edit.Rules) == n {
			return core.NotFoundError("vault grant")
		}
		return nil
	})
}

func (c *AgentConn) ClientVaultGrants(ctx context.Context, target lcl.VaultTarget) (res []proto.VaultRule, err error) {
	defer c.auditVault(ctx, target, "inspect")(&err)
	rules, err := c.inspectVault(ctx, target)
	if err != nil {
		return nil, err
	}
	// Older CLIs print read=true for every rule.
	if slices.ContainsFunc(rules, func(rule proto.VaultRule) bool { return rule.ListOnly }) {
		return nil, core.VersionNotSupportedError("upgrade the client to inspect list-only grants")
	}
	return rules, nil
}

func (c *AgentConn) ClientVaultInspect(ctx context.Context, target lcl.VaultTarget) (res []proto.VaultRule, err error) {
	defer c.auditVault(ctx, target, "inspect")(&err)
	return c.inspectVault(ctx, target)
}

func (c *AgentConn) inspectVault(ctx context.Context, target lcl.VaultTarget) ([]proto.VaultRule, error) {
	m, client, err := c.openVault(ctx, target)
	if err != nil {
		return nil, err
	}
	return client.Grants(m)
}

func (c *AgentConn) ClientVaultRekey(ctx context.Context, target lcl.VaultTarget) (err error) {
	defer c.auditVault(ctx, target, "rekey")(&err)
	m, client, err := c.openVault(ctx, target)
	if err != nil {
		return err
	}
	// Rotate a stale team key first, so the new vault keys are not sealed
	// to a team key that a revoked device holds (KB-KEYS-01).
	if tid, err := target.Workspace.TeamID(); err == nil {
		au := m.G().ActiveUser()
		if au == nil {
			return core.NoActiveUserError{}
		}
		id := proto.FQParty{Host: target.Actor.HostID, Party: target.Workspace}
		if err := m.G().VaultAccessGuard(ctx, au, id)(); err != nil {
			return err
		}
		if owner, err := au.Role().Eq(proto.OwnerRole); err != nil || !owner {
			return vault.ErrDenied
		}
		fqt := proto.FQTeam{Team: tid, Host: target.Actor.HostID}
		if _, err := libclient.RotateTeamKey(m, au, fqt); err != nil {
			return err
		}
	}
	return client.Rekey(m)
}
