// Package vault verifies the signed part of an ikc workspace.
// Paths and seeds are only available to the client that opens a key box.
package vault

import (
	"math"

	"github.com/foks-proj/go-foks/lib/core"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"golang.org/x/crypto/nacl/secretbox"
)

const (
	ErrDenied  = core.PermissionError("vault access denied")
	ErrStale   = core.KVRaceError("vault state changed")
	ErrExpired = core.PermissionError("vault grant expired")
	ErrRekey   = core.PermissionError("vault keys need rotation")
	ErrInvalid = core.ValidationError("invalid vault record")

	// Publication is a single transaction for small workspaces. Bound the
	// encoded snapshot before storing or processing the complete directory.
	MaxSnapshotBytes = 4 << 20
)

func verifyKey(party proto.PartyID, key proto.EntityID) (core.EntityPublic, error) {
	if party.Check() != nil || len(key) != 33 || key.Type() != party.EntityID().Type().RollingType() {
		return nil, ErrInvalid
	}
	return core.ImportEntityPublic(key)
}

// VerifyManifest requires the owner's key from the verified FOKS identity.
// Never use a key supplied by the manifest itself as the trust anchor.
func VerifyManifest(workspace proto.FQParty, owner proto.EntityID, manifest *proto.VaultManifest) (proto.StdHash, error) {
	var zero proto.StdHash
	if manifest == nil || !manifest.Head.Workspace.Eq(workspace) || manifest.Head.AssertNormalized() != nil {
		return zero, ErrInvalid
	}
	key, err := verifyKey(workspace.Party, owner)
	if err != nil {
		return zero, err
	}
	if err := key.Verify(manifest.Sig, &manifest.Head); err != nil {
		return zero, err
	}
	if manifest.Directory != nil {
		digest, err := core.PrefixedHash(manifest.Directory)
		if err != nil {
			return zero, err
		}
		if !digest.Eq(manifest.Head.DirectoryHash) {
			return zero, ErrInvalid
		}
		if err := checkDirectory(workspace.Party, owner, manifest.Directory); err != nil {
			return zero, err
		}
	}
	hash, err := core.PrefixedHash(&manifest.Head)
	if err != nil {
		return zero, err
	}
	return *hash, nil
}

// HybridBox restores the crypto envelope after checking the signed vault
// tag. Never treat an unknown tag as a value key.
func HybridBox(b proto.VaultBox) (proto.Box, error) {
	typ, err := b.GetT()
	if err != nil {
		return proto.Box{}, ErrInvalid
	}
	var h proto.BoxHybrid
	switch typ {
	case proto.VaultBoxType_HYBRID:
		h = b.Hybrid()
	case proto.VaultBoxType_NAME:
		h = b.Name()
	case proto.VaultBoxType_POLICY_V2:
		h = b.PolicyV2()
	default:
		return proto.Box{}, ErrInvalid
	}
	box := proto.NewBoxWithHybrid(h)
	if _, err := core.OpenBoxHybrid(box); err != nil {
		return proto.Box{}, ErrInvalid
	}
	return box, nil
}

func checkDirectory(workspace proto.PartyID, owner proto.EntityID, d *proto.VaultDirectory) error {
	if _, err := HybridBox(d.PolicyBox); err != nil || d.PolicyBox.T == proto.VaultBoxType_NAME {
		return ErrInvalid
	}
	seen := make(map[proto.VaultID]bool)
	for _, entry := range d.Entries {
		if seen[entry.Resource] || entry.Resource == (proto.VaultID{}) {
			return ErrInvalid
		}
		seen[entry.Resource] = true
		recipients := make(map[string]bool)
		for _, share := range entry.Shares {
			if recipients[string(share.Recipient)] || share.Expires > math.MaxInt64 {
				return ErrInvalid
			}
			recipients[string(share.Recipient)] = true
			if _, err := HybridBox(share.KeyBox); err != nil {
				return ErrInvalid
			}
			switch share.KeyBox.T {
			case proto.VaultBoxType_HYBRID:
			case proto.VaultBoxType_NAME:
				if !share.List || share.Update || d.PolicyBox.T != proto.VaultBoxType_POLICY_V2 {
					return ErrInvalid
				}
			default:
				return ErrInvalid
			}
			if _, err := verifyKey(share.Recipient, share.VerifyKey); err != nil {
				return err
			}
			teamMember := workspace.IsTeam() && !share.Recipient.Eq(workspace)
			if teamMember != (share.Membership != 0) {
				return ErrInvalid
			}
			if share.Recipient.Eq(workspace) {
				if !share.VerifyKey.Eq(owner) || !share.List || !share.Update || share.Expires != 0 {
					return ErrInvalid
				}
			} else if !share.Recipient.IsUser() {
				return ErrInvalid
			}
		}
		if !recipients[string(workspace)] {
			return ErrInvalid
		}
	}
	return nil
}

// An entry is the complete set of effective grants for one resource.
// Its ID is stable across policy revisions. Location in an array is not an ID.
func Find(d *proto.VaultDirectory, id proto.VaultID) (*proto.VaultEntry, int, error) {
	if d != nil {
		for i := range d.Entries {
			if d.Entries[i].Resource == id {
				return &d.Entries[i], i, nil
			}
		}
	}
	return nil, 0, ErrDenied
}

func expired(s *proto.VaultShare, now proto.Time) bool {
	return s.Expires != 0 && now >= s.Expires
}

// DirectoryGrant authorizes opening the recipient's envelope. A name
// envelope grants no access to the corresponding value.
func DirectoryGrant(entry *proto.VaultEntry, actor proto.PartyID, now proto.Time) (*proto.VaultShare, error) {
	for i := range entry.Shares {
		share := &entry.Shares[i]
		if share.Recipient.Eq(actor) {
			if expired(share, now) {
				return nil, ErrExpired
			}
			if share.KeyBox.T != proto.VaultBoxType_HYBRID &&
				!(share.KeyBox.T == proto.VaultBoxType_NAME && share.List && !share.Update) {
				return nil, ErrDenied
			}
			return share, nil
		}
	}
	return nil, ErrDenied
}

func ReadGrant(entry *proto.VaultEntry, actor proto.PartyID, now proto.Time) (*proto.VaultShare, error) {
	share, err := DirectoryGrant(entry, actor, now)
	if err != nil {
		return nil, err
	}
	if share.KeyBox.T != proto.VaultBoxType_HYBRID {
		return nil, ErrDenied
	}
	return share, nil
}

func AuthorizeUpdate(entry *proto.VaultEntry, actor proto.PartyID, now proto.Time) error {
	share, err := ReadGrant(entry, actor, now)
	if err != nil {
		return err
	}
	if !share.Update {
		return ErrDenied
	}
	// An expired reader could retain the old seed. The owner must rotate it
	// before anyone can publish new data for this resource.
	for i := range entry.Shares {
		if expired(&entry.Shares[i], now) {
			return ErrRekey
		}
	}
	return nil
}

// VerifyValue checks authorship against the owner-signed directory.
// Expiry governs admission of new writes, not the provenance of old values.
func VerifyValue(head proto.StdHash, entry *proto.VaultEntry, signed *proto.SignedVaultValue) error {
	if entry == nil || signed == nil {
		return ErrInvalid
	}
	v := &signed.Value
	if v.AssertNormalized() != nil || !head.Eq(v.HeadHash) || entry.Resource != v.Resource {
		return ErrInvalid
	}
	// The server can check the envelope without opening it. Even an
	// empty value has a serialized payload in addition to the NaCl tag.
	typ, err := v.Data.GetT()
	if err != nil || typ != proto.BoxType_NACL || len(v.Data.Nacl().Ciphertext) <= secretbox.Overhead {
		return ErrInvalid
	}
	for _, share := range entry.Shares {
		if share.KeyBox.T == proto.VaultBoxType_HYBRID && share.Update && share.Recipient.Eq(v.Writer) {
			key, err := verifyKey(v.Writer, share.VerifyKey)
			if err != nil {
				return err
			}
			return key.Verify(signed.Sig, v)
		}
	}
	return ErrDenied
}
