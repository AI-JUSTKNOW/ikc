// Package libvault provides end-to-end encrypted personal and team vaults.
// The caller supplies a stable FOKS workspace ID. Public keys are loaded
// from verified FOKS chains, independently of the vault service.
package libvault

import (
	"slices"

	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/lib/vault"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/foks-proj/go-foks/proto/rem"
)

type Client struct {
	user      *libclient.UserContext
	workspace proto.FQParty
}

// Open binds a client to the currently active account. Each operation
// starts a new session so it sees current keys and team membership.
func Open(m libclient.MetaContext, workspace proto.FQParty) (*Client, error) {
	au := m.G().ActiveUser()
	if au == nil {
		return nil, core.NoActiveUserError{}
	}
	if workspace.Party.Check() != nil || !workspace.Host.Eq(au.HostID()) {
		return nil, vault.ErrDenied
	}
	workspace.Party = slices.Clone(workspace.Party)
	return &Client{user: au, workspace: workspace}, nil
}

func (c *Client) Account() proto.FQUser { return c.user.FQU() }

type session struct {
	*Client
	m       libclient.MetaContext
	check   func() error
	rpc     rem.VaultClient
	close   func()
	auth    rem.KVAuth
	db      *libclient.DB
	team    *libclient.TeamWrapper
	actor   *core.SPSBoxer
	owner   *core.SPSBoxer
	key     core.SharedPrivateSuiter
	history libclient.SharedKeySequence
}

func (c *Client) session(m libclient.MetaContext) (*session, error) {
	guard := m.G().VaultAccessGuard(m.Ctx(), c.user, c.workspace)
	if err := guard(); err != nil {
		return nil, err
	}
	isOwner, err := c.user.Role().Eq(proto.OwnerRole)
	if err != nil || !isOwner {
		return nil, vault.ErrDenied
	}
	s := &session{Client: c, m: m, check: guard}
	if err := s.loadIdentity(); err != nil {
		return nil, err
	}
	s.db, err = m.G().Db(m.Ctx(), libclient.DbTypeHard)
	if err != nil {
		return nil, err
	}
	cert, err := c.user.ClientCert(m)
	if err != nil {
		return nil, err
	}
	home := c.user.HomeServer()
	if home == nil {
		return nil, core.HomeError("no home server")
	}
	cli, err := home.RPCClient(m, proto.ServerType_KVStore, cert)
	if err != nil {
		return nil, err
	}
	// This connection belongs to one operation. The account's identity
	// client and checkpoint database are shared and must stay available.
	s.rpc = core.NewVaultClient(cli, m)
	s.close = cli.Shutdown
	return s, nil
}

func (s *session) loadIdentity() error {
	me := s.user.FQParty()
	if team := s.workspace.FQTeam(); team != nil {
		record, err := s.user.TeamMinder().LoadTeamWithFQTeam(s.m, *team, libclient.LoadTeamOpts{Refresh: true})
		if err != nil {
			return err
		}
		s.team = record.Tw()
		member, err := s.team.GetMember(me, proto.OwnerRole)
		if err != nil || member == nil || !s.team.FQTeam().FQParty().Eq(s.workspace) {
			return vault.ErrDenied
		}
		ring := s.team.KeyRing()
		pub, err := ring.CurrentPublicSuiteAtRole(core.OwnerRole)
		if err != nil {
			return err
		}
		if pub == nil {
			return vault.ErrDenied
		}
		s.owner = &core.SPSBoxer{SharedPublicSuite: *pub, Parent: s.workspace}
		owner, err := member.Mr.DstRole.Eq(proto.OwnerRole)
		if err != nil {
			return err
		}
		if owner {
			token := s.team.VOBearerToken()
			s.history, err = ring.PrivateKeysForRole(s.m, proto.OwnerRole)
			if err != nil {
				return err
			}
			if token == nil || s.history == nil || s.history.Current() == nil {
				return vault.ErrDenied
			}
			s.key = s.history.Current()
			s.auth = rem.NewKVAuthWithTeam(*token)
			s.actor = s.owner
			return nil
		}
	}

	manager, err := s.user.GetSharedKeyManager(s.m)
	if err != nil {
		return err
	}
	keys, err := manager.PrivateKeysForRole(s.m, proto.OwnerRole)
	if err != nil {
		return err
	}
	if keys == nil || keys.Current() == nil {
		return vault.ErrDenied
	}
	s.key = keys.Current()
	s.actor, err = core.PublicizeToSPSBoxer(s.key, me)
	if err != nil {
		return err
	}
	if me.Eq(s.workspace) {
		s.owner = s.actor
		s.history = keys
	} else if s.owner == nil {
		s.owner, err = s.userKey(*s.workspace.FQUser())
	}
	return err
}

// Use the verified local FOKS key history only to read an older snapshot
// so that a surviving owner can rotate the vault after device revocation.
// The checkpoint rejects a generation below the pinned one before any
// use, and begin accepts a retired generation only for Rekey.
func (s *session) openKeys(gen proto.Generation) (*core.SPSBoxer, core.SharedPrivateSuiter, error) {
	if gen == s.owner.Gen {
		return s.owner, s.key, nil
	}
	if !s.manages() || !gen.IsValid() || gen > s.owner.Gen || s.history == nil {
		return nil, nil, vault.ErrRekey
	}
	key := s.history.At(gen)
	if key == nil {
		return nil, nil, vault.ErrRekey
	}
	pub, err := core.PublicizeToSPSBoxer(key, s.workspace)
	return pub, key, err
}

// An account can leave a team and later rejoin with the same user key.
// Bind grants to the membership link in the verified team chain.
func (s *session) membership(p proto.FQParty) (proto.Seqno, error) {
	if s.team == nil || p.Eq(s.workspace) {
		return 0, nil
	}
	member, err := s.team.GetMember(p, proto.OwnerRole)
	if err != nil {
		return 0, err
	}
	if member == nil || member.Seqno == 0 {
		return 0, vault.ErrDenied
	}
	// Team owners already act as the workspace. A narrower grant cannot
	// restrict them and must not appear to do so in a preview.
	owner, err := member.Mr.DstRole.Eq(proto.OwnerRole)
	if err != nil {
		return 0, err
	}
	if owner {
		return 0, core.BadArgsError("team owners already have full vault access")
	}
	return member.Seqno, nil
}

// The user loader checks the chain and the key's inclusion in it. A
// team grant additionally requires direct membership in that team.
func (s *session) userKey(u proto.FQUser) (*core.SPSBoxer, error) {
	if !u.HostID.Eq(s.workspace.Host) || u.FQParty().Party.Check() != nil {
		return nil, vault.ErrDenied
	}
	// LoadModeForAdHoc authenticates a local user on a private host and
	// honors open viewership where configured. Teams can use their own
	// existing view permissions on a private host.
	arg := libclient.LoadUserArg{Uid: u.Uid, ActiveUser: s.user, LoadMode: libclient.LoadModeForAdHoc}
	if s.team != nil {
		open, err := s.user.HasOpenUserViewership(s.m)
		if err != nil {
			return nil, err
		}
		if !open && !s.team.FQTeam().Team.IsAdHocTeam() {
			arg.LoadMode = libclient.LoadModeOthers
			arg.TeamVOBearerToken = s.team.VOBearerToken()
			if arg.TeamVOBearerToken == nil {
				return nil, vault.ErrDenied
			}
		}
	}
	uw, err := libclient.LoadUser(s.m, arg)
	if err != nil {
		return nil, err
	}
	key, err := uw.LatestOwnerPUK()
	if err != nil {
		return nil, err
	}
	if key == nil {
		return nil, vault.ErrDenied
	}
	return &core.SPSBoxer{
		Parent:            u.FQParty(),
		SharedPublicSuite: core.SharedPublicSuite{SharedKey: key.Sk, HEPK: key.Hepk},
	}, nil
}

func (s *session) manages() bool   { return s.actor.Parent.Eq(s.workspace) }
func (s *session) now() proto.Time { return proto.ExportTime(s.m.G().Now()) }
