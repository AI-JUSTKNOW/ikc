package vault

import (
	"encoding/hex"
	"testing"

	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/lib/kv"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/stretchr/testify/require"
)

// The earlier client used Box.HYBRID in both positions. These fixed
// synthetic bytes and digests came from that encoder. A changed encoding
// breaks signed directories and the compare-and-swap on a later edit.
func TestIkcVaultLegacyEncoding(t *testing.T) {
	raw, err := hex.DecodeString(
		"929192c410010000000000000000000000000000009197c403010203c403030201c3c300920281a132920181a13194c000c0920081a13092" +
			"c41000000000000000000000000000000000c40304050600920281a132920181a13194c000c0920081a13092c41000000000000000000000000000000000c403040506")
	require.NoError(t, err)
	var d proto.VaultDirectory
	require.NoError(t, core.DecodeFromBytes(&d, raw))
	require.Equal(t, proto.VaultBoxType_HYBRID, d.PolicyBox.T)
	require.Equal(t, proto.VaultBoxType_HYBRID, d.Entries[0].Shares[0].KeyBox.T)
	digest, err := core.PrefixedHash(&d)
	require.NoError(t, err)
	require.Equal(t, "JefzuSA1yigh6UX86TeyDazQr3MX0iROjdE3sYUMUEs", digest.String())
	snapshot := proto.VaultSnapshot{Manifest: proto.VaultManifest{
		Directory: &d, Head: proto.VaultHead{Revision: 1, OwnerGen: 1, DirectoryHash: *digest},
		Sig: proto.NewSignatureWithEddsa(proto.Ed25519Signature{}),
	}}
	cas, err := core.PrefixedHash(&snapshot)
	require.NoError(t, err)
	require.Equal(t, "Sa8ZIAFNzCoKFvRLBf7uudGiMCFqEpWxGqrWpQtvUzZ", cas.String())
}

func TestIkcVaultSignatures(t *testing.T) {
	id := core.RandomFQU().FQParty()
	signer := func() (*core.SharedPrivateSuite25519, *core.SPSBoxer) {
		key, err := core.NewSharedPrivateSuite25519(proto.EntityType_PUKVerify, proto.OwnerRole,
			core.RandomSecretSeed32(), proto.FirstGeneration, id.Host)
		require.NoError(t, err)
		pub, err := core.PublicizeToSPSBoxer(key, id)
		require.NoError(t, err)
		return key, pub
	}
	owner, pub := signer()
	_, wrong := signer()
	seed := core.RandomSecretSeed32()
	resource := proto.VaultID{1}
	wrapped, err := owner.BoxFor(&proto.VaultKeyPayload{
		Workspace: id, Revision: 1, Resource: resource, Recipient: id.Party, Path: "/test/URL", Seed: seed,
	}, pub, core.BoxOpts{})
	require.NoError(t, err)
	policy, err := owner.BoxFor(&proto.VaultPolicy{Workspace: id, Revision: 1}, pub, core.BoxOpts{})
	require.NoError(t, err)
	share := proto.VaultShare{Recipient: id.Party, VerifyKey: pub.VerifyKey, List: true, Update: true, KeyBox: proto.NewVaultBoxWithHybrid(wrapped.Hybrid())}
	entry := proto.VaultEntry{Resource: resource, Shares: []proto.VaultShare{share}}
	dir := proto.VaultDirectory{PolicyBox: proto.NewVaultBoxWithHybrid(policy.Hybrid()), Entries: []proto.VaultEntry{entry}}
	sign := func(d proto.VaultDirectory) proto.VaultManifest {
		digest, err := core.PrefixedHash(&d)
		require.NoError(t, err)
		h := proto.VaultHead{Workspace: id, Revision: 1, DirectoryHash: *digest, OwnerGen: 1}
		sig, err := owner.Sign(&h)
		require.NoError(t, err)
		return proto.VaultManifest{Head: h, Sig: *sig, Directory: &d}
	}
	manifest := sign(dir)
	hash, err := VerifyManifest(id, pub.VerifyKey, &manifest)
	require.NoError(t, err)
	_, err = VerifyManifest(id, wrong.VerifyKey, &manifest)
	require.ErrorIs(t, err, core.VerifyError("signature verification failed"))
	_, err = VerifyManifest(core.RandomFQU().FQParty(), pub.VerifyKey, &manifest)
	require.ErrorIs(t, err, ErrInvalid)
	newer := manifest
	newer.Head.Revision++
	_, err = VerifyManifest(id, pub.VerifyKey, &newer)
	require.ErrorIs(t, err, core.VerifyError("signature verification failed"))
	changed := manifest
	changed.Directory = &proto.VaultDirectory{Entries: []proto.VaultEntry{entry}, PolicyBox: proto.NewVaultBoxWithHybrid(wrapped.Hybrid())}
	_, err = VerifyManifest(id, pub.VerifyKey, &changed)
	require.ErrorIs(t, err, ErrInvalid)
	headOnly := manifest
	headOnly.Directory = nil
	checkpoint, err := VerifyManifest(id, pub.VerifyKey, &headOnly)
	require.NoError(t, err)
	require.Equal(t, hash, checkpoint)

	// Even an owner-signed directory must have one owner share per
	// resource, unique IDs and no duplicate recipients.
	for _, entries := range [][]proto.VaultEntry{
		{entry, entry},
		{{Resource: resource}},
		{{Resource: resource, Shares: []proto.VaultShare{share, share}}},
		{{Shares: []proto.VaultShare{share}}},
	} {
		bad := sign(proto.VaultDirectory{Entries: entries, PolicyBox: proto.NewVaultBoxWithHybrid(policy.Hybrid())})
		_, err = VerifyManifest(id, pub.VerifyKey, &bad)
		require.ErrorIs(t, err, ErrInvalid)
	}

	// A name envelope requires a marked policy even when an owner
	// signs the directory. It cannot also be a writer's envelope.
	name := proto.VaultShare{
		Recipient: core.RandomUID().ToPartyID(), VerifyKey: wrong.VerifyKey,
		KeyBox: proto.NewVaultBoxWithName(wrapped.Hybrid()), List: true,
	}
	mixed := proto.VaultEntry{Resource: resource, Shares: []proto.VaultShare{share, name}}
	withName := proto.VaultDirectory{Entries: []proto.VaultEntry{mixed}, PolicyBox: dir.PolicyBox}
	bad := sign(withName)
	_, err = VerifyManifest(id, pub.VerifyKey, &bad)
	require.ErrorIs(t, err, ErrInvalid)
	withName.PolicyBox = proto.NewVaultBoxWithPolicyV2(policy.Hybrid())
	valid := sign(withName)
	_, err = VerifyManifest(id, pub.VerifyKey, &valid)
	require.NoError(t, err)
	mixed.Shares[1].Update = true
	bad = sign(withName)
	_, err = VerifyManifest(id, pub.VerifyKey, &bad)
	require.ErrorIs(t, err, ErrInvalid)
	mixed.Shares[1].Update = false
	mixed.Shares[1].List = false
	bad = sign(withName)
	_, err = VerifyManifest(id, pub.VerifyKey, &bad)
	require.ErrorIs(t, err, ErrInvalid)

	plain := proto.VaultPlaintext("test")
	box, err := kv.NewKeyBundle(&seed).Box(&plain)
	require.NoError(t, err)
	v := proto.VaultValue{HeadHash: hash, Resource: resource, Version: 1, Writer: id.Party, Data: *box}
	sig, err := owner.Sign(&v)
	require.NoError(t, err)
	signed := proto.SignedVaultValue{Value: v, Sig: *sig}
	require.NoError(t, VerifyValue(hash, &entry, &signed))
	require.ErrorIs(t, VerifyValue(proto.StdHash{2}, &entry, &signed), ErrInvalid)
	other := entry
	other.Resource = proto.VaultID{2}
	require.ErrorIs(t, VerifyValue(hash, &other, &signed), ErrInvalid)
	mutated := signed
	mutated.Value.Version++
	require.ErrorIs(t, VerifyValue(hash, &entry, &mutated), core.VerifyError("signature verification failed"))
	mutated.Value = v
	mutated.Value.Writer = core.RandomUID().ToPartyID()
	require.ErrorIs(t, VerifyValue(hash, &entry, &mutated), ErrDenied)
	v.Data = proto.NewSecretBoxWithNacl(proto.NaclSecretBox{})
	sig, err = owner.Sign(&v)
	require.NoError(t, err)
	require.ErrorIs(t, VerifyValue(hash, &entry, &proto.SignedVaultValue{Value: v, Sig: *sig}), ErrInvalid)
}
