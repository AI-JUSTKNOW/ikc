package libvault

import (
	"slices"

	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/lib/vault"
	"github.com/foks-proj/go-foks/proto/lcl"
	proto "github.com/foks-proj/go-foks/proto/lib"
)

// Grants returns the owner's stored rules, including expired rules that
// still need rotation. Inspection does not require access to any value.
func (c *Client) Grants(m libclient.MetaContext) ([]proto.VaultRule, error) {
	s, err := c.session(m)
	if err != nil {
		return nil, err
	}
	defer s.close()
	e, err := s.begin(false, false)
	if err != nil {
		return nil, err
	}
	return e.Rules, nil
}

// The proposed rule is always appended last. The digest is a precondition,
// never an authorization credential. Recheck the owner and all recipients
// through the same grant plan used to seal the actual snapshot.
func (p *grantPlan) review(s *session, head proto.StdHash) (*proto.StdHash, error) {
	if len(p.bound) == 0 {
		return nil, vault.ErrInvalid
	}
	rule := p.bound[len(p.bound)-1]
	return core.PrefixedHash(&lcl.VaultGrantReview{
		Target: lcl.VaultTarget{Actor: s.Account(), Workspace: s.workspace.Party},
		Head:   head, OwnerKey: s.owner.VerifyKey, Rule: rule,
		RecipientKey: p.recipients[rule.Recipient].VerifyKey,
	})
}

// PreviewGrant checks the proposed access against the signed directory.
// Only owners may see these paths, even for an empty folder.
func (c *Client) PreviewGrant(m libclient.MetaContext, rule proto.VaultRule) (lcl.VaultGrantPreview, error) {
	var zero lcl.VaultGrantPreview
	s, err := c.session(m)
	if err != nil {
		return zero, err
	}
	defer s.close()
	e, err := s.begin(false, false)
	if err != nil {
		return zero, err
	}
	e.Rules = append(e.Rules, rule)
	plan, err := e.plan(s)
	if err != nil {
		return zero, err
	}
	token, err := plan.review(s, e.headHash)
	if err != nil {
		return zero, err
	}
	rule = plan.bound[len(plan.bound)-1]
	paths := make([]proto.KVPath, 0)
	for path, rules := range plan.rules {
		if slices.Contains(rules, rule) {
			paths = append(paths, path)
		}
	}
	slices.Sort(paths)
	if err := s.check(); err != nil {
		return zero, err
	}
	return lcl.VaultGrantPreview{Rule: rule, Paths: paths, Token: *token}, nil
}

const ErrGrantConfirmation = core.BadArgsError("owner confirmation required, preview the grant and confirm with --if-preview")

// Grant applies a rule only if it matches the owner's preview.
func (c *Client) Grant(m libclient.MetaContext, rule proto.VaultRule, expected *proto.StdHash) error {
	if expected == nil {
		return ErrGrantConfirmation
	}
	e, err := c.Begin(m)
	if err != nil {
		return err
	}
	e.Rules = append(e.Rules, rule)
	return e.commit(m, expected)
}
