package libvault

import (
	"errors"
	"maps"
	"math"
	"slices"

	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/lib/vault"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/foks-proj/go-foks/proto/rem"
)

// Edit holds the complete desired state in the owner's process. Commit
// compares the signed directory and all values with the original snapshot.
// Use Update for changing a value without republishing the directory.
type Edit struct {
	Secrets map[proto.KVPath][]byte
	Rules   []proto.VaultRule

	client      *Client
	revision    proto.KVVersion
	headHash    proto.StdHash
	expected    proto.StdHash
	ids         map[proto.KVPath]proto.VaultID
	stored      map[proto.KVPath]bool // secret names already in the signed directory
	storedRules []proto.VaultRule     // rules already in the signed policy
	// ownerGen is the owner key generation that this edit's rules and
	// values are trusted under. Commit refuses any other generation.
	ownerGen proto.Generation
}

// Begin loads an owner-only edit. Starting a new vault requires both an
// explicit not-found response and no prior checkpoint on this client.
func (c *Client) Begin(m libclient.MetaContext) (*Edit, error) {
	s, err := c.session(m)
	if err != nil {
		return nil, err
	}
	defer s.close()
	return s.begin(true, false)
}

// Only Begin returns a mutable edit to the caller. For previews and
// inspection load the signed directory and policy without reading values.
//
// A head signed by a retired owner key gives ErrRekey, except for Rekey.
// A holder of the retired key can have signed that head, so its policy is
// not evidence of the owner's intent. Rekey keeps the values for the
// owner, drops every rule, and the owner must approve each grant again.
func (s *session) begin(loadValues, rekey bool) (*Edit, error) {
	if !s.manages() {
		return nil, vault.ErrDenied
	}
	e := &Edit{
		client: s.Client, revision: 1,
		Secrets:  make(map[proto.KVPath][]byte),
		ids:      make(map[proto.KVPath]proto.VaultID),
		stored:   make(map[proto.KVPath]bool),
		ownerGen: s.owner.Gen,
	}
	d, err := s.describe("", rekey)
	if errors.Is(err, core.NotFoundError("vault")) {
		if err := s.db.CheckVaultMissing(s.m.Ctx(), s.workspace); err != nil {
			return nil, err
		}
		if err := s.check(); err != nil {
			return nil, err
		}
		return e, nil
	}
	if err != nil {
		return nil, err
	}
	// describe opens a retired generation only for a verified owner, and
	// only after the checkpoint accepted the head. A newer one is invalid.
	retired := d.manifest.Head.OwnerGen != s.owner.Gen
	if retired && !rekey {
		return nil, vault.ErrRekey
	}
	policyBox := d.manifest.Directory.PolicyBox
	box, err := vault.HybridBox(policyBox)
	if err != nil {
		return nil, err
	}
	var policy proto.VaultPolicy
	if _, err := d.key.UnboxFor(&policy, box, d.issuer); err != nil {
		return nil, err
	}
	if !policy.Workspace.Eq(s.workspace) || policy.Revision != d.manifest.Head.Revision ||
		usesNamesOnly(policy.Rules) != (policyBox.T == proto.VaultBoxType_POLICY_V2) {
		return nil, vault.ErrInvalid
	}
	e.headHash = d.hash
	e.revision = policy.Revision + 1
	e.Rules = policy.Rules
	if retired {
		e.Rules = nil
	}
	e.storedRules = slices.Clone(e.Rules)
	for path := range d.byPath {
		e.stored[path] = true
	}
	if !loadValues {
		for path := range d.byPath {
			e.Secrets[path] = nil
		}
		if err := s.check(); err != nil {
			return nil, err
		}
		return e, nil
	}
	values := make(map[proto.VaultID]proto.SignedVaultValue, len(d.byPath))
	for path, r := range d.byPath {
		value, data, err := s.fetch(d, r, nil)
		if err != nil {
			return nil, err
		}
		e.Secrets[path] = data
		e.ids[path] = r.entry.Resource
		values[r.entry.Resource] = value
	}
	snapshot := proto.VaultSnapshot{Manifest: d.manifest}
	for _, entry := range d.manifest.Directory.Entries {
		value, ok := values[entry.Resource]
		if !ok {
			return nil, vault.ErrInvalid
		}
		snapshot.Values = append(snapshot.Values, value)
	}
	digest, err := core.PrefixedHash(&snapshot)
	if err != nil {
		return nil, err
	}
	e.expected = *digest
	if err := s.check(); err != nil {
		return nil, err
	}
	return e, nil
}

func (e *Edit) noSecretPrefix(path proto.KVPath) bool {
	for i, ch := range path {
		if ch == '/' && i > 0 {
			if _, ok := e.Secrets[path[:i]]; ok {
				return false
			}
		}
	}
	return true
}

func (e *Edit) validSecretPath(path proto.KVPath) bool {
	if !validPath(path) && !(e.stored[path] && storedPath(path)) {
		return false
	}
	return e.noSecretPrefix(path)
}

// Legacy paths that fail validPath stay usable only for unchanged rules
// loaded from the signed policy; never allow a new recipient or a wider rule.
func (e *Edit) validRule(rule proto.VaultRule) bool {
	if !validPath(rule.Path) && !(storedPath(rule.Path) && slices.Contains(e.storedRules, rule)) {
		return false
	}
	return e.noSecretPrefix(rule.Path)
}

// A path cannot be both a folder and a secret. Reject overlapping rules
// for a recipient to avoid implicitly combining their actions or expiry.
func (e *Edit) expand(workspace proto.FQParty, now proto.Time, rules []proto.VaultRule) (map[proto.KVPath][]proto.VaultRule, error) {
	out := make(map[proto.KVPath][]proto.VaultRule)
	for path := range e.Secrets {
		if !e.validSecretPath(path) {
			return nil, vault.ErrInvalid
		}
	}
	for i, rule := range rules {
		user := rule.Recipient.FQParty()
		if (rule.ListOnly && (!rule.List || rule.Update)) ||
			!e.validRule(rule) || rule.Expires > math.MaxInt64 || user.Party.Check() != nil || !user.Party.IsUser() ||
			!user.Host.Eq(workspace.Host) || user.Eq(workspace) {
			return nil, vault.ErrInvalid
		}
		if rule.Expires != 0 && rule.Expires <= now {
			return nil, vault.ErrExpired
		}
		_, isSecret := e.Secrets[rule.Path]
		if rule.Folder == isSecret {
			return nil, vault.ErrInvalid
		}
		for _, other := range rules[:i] {
			if !other.Recipient.Eq(rule.Recipient) {
				continue
			}
			if rule.Path == other.Path || (other.Folder && beneath(rule.Path, other.Path)) ||
				(rule.Folder && beneath(other.Path, rule.Path)) {
				return nil, vault.ErrInvalid
			}
		}
		for path := range e.Secrets {
			if (rule.Folder && !beneath(path, rule.Path)) || (!rule.Folder && path != rule.Path) {
				continue
			}
			out[path] = append(out[path], rule)
		}
	}
	return out, nil
}

func (s *session) wrap(payload proto.VaultKeyPayload, key *core.SPSBoxer, rule proto.VaultRule) (proto.VaultShare, error) {
	payload.Recipient = key.Parent.Party
	var content core.CryptoPayloader = &payload
	if rule.ListOnly {
		content = &proto.VaultNamePayload{
			Workspace: payload.Workspace, Revision: payload.Revision, Resource: payload.Resource,
			Recipient: payload.Recipient, Path: payload.Path,
		}
	} else if !rule.List {
		hash, err := core.PrefixedHash(&payload)
		if err != nil {
			return proto.VaultShare{}, err
		}
		payload.Path, payload.PathHash = "", *hash
	}
	box, err := s.key.BoxFor(content, key, core.BoxOpts{})
	if err != nil {
		return proto.VaultShare{}, err
	}
	envelope := proto.NewVaultBoxWithHybrid(box.Hybrid())
	if rule.ListOnly {
		envelope = proto.NewVaultBoxWithName(box.Hybrid())
	}
	return proto.VaultShare{
		Recipient: payload.Recipient, VerifyKey: key.VerifyKey, KeyBox: envelope,
		List: rule.List, Update: rule.Update, Expires: rule.Expires, Membership: rule.Membership,
	}, nil
}

func usesNamesOnly(rules []proto.VaultRule) bool {
	return slices.ContainsFunc(rules, func(r proto.VaultRule) bool { return r.ListOnly })
}

type grantPlan struct {
	bound      []proto.VaultRule
	rules      map[proto.KVPath][]proto.VaultRule
	recipients map[proto.FQUser]*core.SPSBoxer
}

func (e *Edit) plan(s *session) (*grantPlan, error) {
	bound := slices.Clone(e.Rules)
	for i, rule := range bound {
		seqno, err := s.membership(rule.Recipient.FQParty())
		if err != nil {
			return nil, err
		}
		if rule.Membership != 0 && rule.Membership != seqno {
			return nil, vault.ErrRekey
		}
		bound[i].Membership = seqno
	}
	rules, err := e.expand(s.workspace, s.now(), bound)
	if err != nil {
		return nil, err
	}
	recipients := make(map[proto.FQUser]*core.SPSBoxer)
	for _, rule := range bound {
		if _, ok := recipients[rule.Recipient]; !ok {
			key, err := s.userKey(rule.Recipient)
			if err != nil {
				return nil, err
			}
			recipients[rule.Recipient] = key
		}
	}
	return &grantPlan{bound: bound, rules: rules, recipients: recipients}, nil
}

func (e *Edit) snapshot(s *session, plan *grantPlan) (*proto.VaultSnapshot, error) {
	policy := proto.VaultPolicy{Workspace: s.workspace, Revision: e.revision, Rules: plan.bound}
	box, err := s.key.BoxFor(&policy, s.owner, core.BoxOpts{})
	if err != nil {
		return nil, err
	}
	d := &proto.VaultDirectory{PolicyBox: proto.NewVaultBoxWithHybrid(box.Hybrid())}
	if usesNamesOnly(plan.bound) {
		d.PolicyBox = proto.NewVaultBoxWithPolicyV2(box.Hybrid())
	}
	// Do not give the server the lexical order of encrypted names.
	paths := slices.Collect(maps.Keys(e.Secrets))
	seeds := make([]proto.SecretSeed32, len(paths))
	for i, path := range paths {
		id, ok := e.ids[path]
		if !ok {
			if err := core.RandomFill(id[:]); err != nil {
				return nil, err
			}
		}
		// Never re-use a seed across policy changes, even if the old
		// path and all remaining grants happen to be identical.
		if err := core.RandomFill(seeds[i][:]); err != nil {
			return nil, err
		}
		p := proto.VaultKeyPayload{
			Workspace: s.workspace, Revision: e.revision, Resource: id, Path: path, Seed: seeds[i],
		}
		own, err := s.wrap(p, s.owner, proto.VaultRule{List: true, Update: true})
		if err != nil {
			return nil, err
		}
		entry := proto.VaultEntry{Resource: id, Shares: []proto.VaultShare{own}}
		for _, rule := range plan.rules[path] {
			share, err := s.wrap(p, plan.recipients[rule.Recipient], rule)
			if err != nil {
				return nil, err
			}
			entry.Shares = append(entry.Shares, share)
		}
		d.Entries = append(d.Entries, entry)
	}

	digest, err := core.PrefixedHash(d)
	if err != nil {
		return nil, err
	}
	head := proto.VaultHead{Workspace: s.workspace, Revision: e.revision, DirectoryHash: *digest, OwnerGen: s.owner.Gen}
	if err := head.AssertNormalized(); err != nil {
		return nil, err
	}
	sig, err := s.key.Sign(&head)
	if err != nil {
		return nil, err
	}
	snap := &proto.VaultSnapshot{Manifest: proto.VaultManifest{Head: head, Sig: *sig, Directory: d}}
	hash, err := vault.VerifyManifest(s.workspace, s.owner.VerifyKey, &snap.Manifest)
	if err != nil {
		return nil, err
	}
	for i, path := range paths {
		value, err := s.seal(hash, d.Entries[i].Resource, 1, seeds[i], e.Secrets[path])
		if err != nil {
			return nil, err
		}
		snap.Values = append(snap.Values, value)
	}
	return snap, nil
}

// Commit publishes one new revision. After a conflict the owner must
// begin a new edit, so another writer's work is never silently replaced.
func (e *Edit) Commit(m libclient.MetaContext) error {
	return e.commit(m, nil)
}

func (e *Edit) commit(m libclient.MetaContext, expected *proto.StdHash) error {
	s, err := e.client.session(m)
	if err != nil {
		return err
	}
	defer s.close()
	return e.publish(s, expected)
}

// Rekey removes obsolete grants together. Revoking them one at a time
// cannot work when the remaining rules would fail membership validation.
// Never transfer a grant to a new membership, even for the same user.
// After an owner key change, Rekey republishes the values under the new
// key with no grants. The owner then approves each grant again with
// PreviewGrant and Grant.
func (c *Client) Rekey(m libclient.MetaContext) error {
	s, err := c.session(m)
	if err != nil {
		return err
	}
	defer s.close()
	e, err := s.begin(true, true)
	if err != nil {
		return err
	}
	now := s.now()
	keep := e.Rules[:0]
	for _, r := range e.Rules {
		if r.Expires != 0 && r.Expires <= now {
			continue
		}
		if s.team != nil {
			member, err := s.team.GetMember(r.Recipient.FQParty(), proto.OwnerRole)
			if err != nil {
				return err
			}
			if member == nil || r.Membership == 0 || member.Seqno != r.Membership {
				continue
			}
		}
		keep = append(keep, r)
	}
	e.Rules = keep
	return e.publish(s, nil)
}

func (e *Edit) publish(s *session, expected *proto.StdHash) error {
	m := s.m
	if !s.manages() {
		return vault.ErrDenied
	}
	// The owner key can change between Begin and Commit. Never sign rules
	// or values that were loaded under another generation.
	if !e.ownerGen.IsValid() || e.ownerGen != s.owner.Gen {
		return vault.ErrRekey
	}
	if err := s.db.CheckVaultOwnerGen(m.Ctx(), s.workspace, s.owner.Gen); err != nil {
		return err
	}
	plan, err := e.plan(s)
	if err != nil {
		return err
	}
	if expected != nil {
		token, err := plan.review(s, e.headHash)
		if err != nil {
			return err
		}
		if expected.IsZero() || !expected.Eq(*token) {
			return vault.ErrStale
		}
	}
	snap, err := e.snapshot(s, plan)
	if err != nil {
		return err
	}
	raw, err := core.EncodeToBytes(snap)
	if err != nil {
		return err
	}
	if len(raw) > vault.MaxSnapshotBytes {
		return vault.ErrInvalid
	}
	arg := rem.VaultPublishArg{Auth: s.auth, Expected: e.expected, Snapshot: *snap}
	if err := s.check(); err != nil {
		return err
	}
	if err := s.rpc.VaultPublish(m.Ctx(), arg); err != nil {
		return err
	}
	head := &snap.Manifest.Head
	if err := s.db.ObserveVaultHead(m.Ctx(), head); err != nil {
		return err
	}
	for i := range snap.Values {
		if err := s.db.ObserveVaultValue(m.Ctx(), head, &snap.Values[i].Value); err != nil {
			return err
		}
	}
	return nil
}
