package lcl

import proto "github.com/foks-proj/go-foks/proto/lib"

func (c *VaultUnlockChallenge) AssertNormalized() error {
	if c == nil || c.Nonce == (proto.VaultID{}) || c.Expires.IsZero() || c.Target.Actor.HostID.IsZero() ||
		c.Target.Actor.Uid.ToPartyID().Check() != nil {
		return proto.DataError("invalid vault session challenge")
	}
	return c.Target.Workspace.Check()
}
