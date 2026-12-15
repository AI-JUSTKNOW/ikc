// Copyright (c) 2025 ne43, Inc.
// Licensed under the MIT License. See LICENSE in the project root for details.

package libclient

import (
	"context"
	"crypto/x509"
	"errors"
	"math"

	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/lib/merkle"
	"github.com/foks-proj/go-foks/proto/lcl"
	proto "github.com/foks-proj/go-foks/proto/lib"
)

type MerkleAgentLocalStorage struct {
	g      *GlobalContext
	hostID proto.HostID
}

func NewMerkleAgentLocalStorage(g *GlobalContext, hostID proto.HostID) *MerkleAgentLocalStorage {
	return &MerkleAgentLocalStorage{g: g, hostID: hostID}
}

func NewMerkleAgent(g *GlobalContext, hid proto.HostID, addr proto.TCPAddr, cp *x509.CertPool) *merkle.Agent {
	opts := core.NewRpcClientOpts().WithName("merkle_agent")
	opts.ConfigConnHook = core.MakeConfigConnHook(proto.ServerType_MerkleQuery, hid, g)
	storage := NewMerkleAgentLocalStorage(g, hid)
	cli := NewRpcClient(g, addr, cp, nil, opts)
	return merkle.NewAgent(g, storage, cli, hid)
}

type merkleEpno struct {
	proto.MerkleEpno
}

func (m merkleEpno) DbKey() (proto.DbKey, error) {
	b, err := core.EncodeToBytes(&m.MerkleEpno)
	if err != nil {
		return nil, err
	}
	return proto.DbKey(b), nil
}

var _ core.DbKeyer = merkleEpno{}

func (a *MerkleAgentLocalStorage) GetRootHashFromCache(ctx context.Context, ep proto.MerkleEpno) (*proto.MerkleRootHash, error) {
	m := NewMetaContext(ctx, a.g)
	var hsh proto.MerkleRootHash
	_, err := m.DbGet(&hsh, DbTypeSoft, &a.hostID, lcl.DataType_MerkleRootHashByEpno, merkleEpno{ep})
	if errors.Is(err, core.RowNotFoundError{}) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &hsh, nil
}

func (a *MerkleAgentLocalStorage) GetRootFromCache(ctx context.Context, ep proto.MerkleEpno) (*proto.MerkleRoot, error) {
	hsh, err := a.GetRootHashFromCache(ctx, ep)
	if err != nil {
		return nil, err
	}
	if hsh == nil {
		return nil, nil
	}
	return a.getRootWithHash(ctx, hsh)
}

func (a *MerkleAgentLocalStorage) getRootWithHash(ctx context.Context, hsh *proto.MerkleRootHash) (*proto.MerkleRoot, error) {
	m := NewMetaContext(ctx, a.g)
	var root proto.MerkleRoot
	_, err := m.DbGet(&root, DbTypeSoft, &a.hostID, lcl.DataType_MerkleRootByHash, hsh)
	if errors.Is(err, core.RowNotFoundError{}) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &root, nil
}

func (a *MerkleAgentLocalStorage) pinnedRoot(m MetaContext) (*proto.MerkleRoot, error) {
	var root proto.MerkleRoot
	_, err := m.DbGet(&root, DbTypeHard, &a.hostID, lcl.DataType_MerkleLatestEpno, core.EmptyKey{})
	if errors.Is(err, core.RowNotFoundError{}) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if v, err := root.GetV(); err != nil || v != proto.MerkleRootVersion_V1 {
		return nil, core.VersionNotSupportedError("merkle root version")
	}
	return &root, nil
}

func (a *MerkleAgentLocalStorage) pinRoot(m MetaContext, root *proto.MerkleRoot) error {
	ep := int64(root.V1().Epno)
	return m.DbPut(DbTypeHard, PutArg{
		Scope: &a.hostID, Typ: lcl.DataType_MerkleLatestEpno, Counter: &ep, Val: root,
	})
}

func (a *MerkleAgentLocalStorage) GetLatestRootFromCache(ctx context.Context) (*proto.MerkleRoot, error) {
	m := NewMetaContext(ctx, a.g)
	c, _, err := m.DbGetCounter(DbTypeHard, &a.hostID, lcl.DataType_MerkleLatestEpno)
	if errors.Is(err, core.RowNotFoundError{}) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if c <= 0 {
		return nil, core.DbError("invalid merkle checkpoint epoch")
	}
	// New clients persist the full root alongside the counter. Another writer
	// can advance both between these reads, so a newer root is also valid.
	root, err := a.pinnedRoot(m)
	if err != nil {
		return nil, err
	}
	ep := proto.MerkleEpno(c)
	if root != nil && root.V1().Epno >= ep {
		return root, nil
	}
	// Older clients only saved the epoch in durable storage.
	legacy, err := a.GetRootFromCache(ctx, ep)
	if err != nil {
		return nil, err
	}
	if legacy == nil {
		return nil, merkle.UncachedRootError{Epno: ep}
	}
	if v, err := legacy.GetV(); err != nil || v != proto.MerkleRootVersion_V1 || legacy.V1().Epno != ep {
		return nil, core.MerkleVerifyError("cached root does not match epoch")
	}
	if root == nil {
		if err := a.pinRoot(m, legacy); err != nil {
			return nil, err
		}
	}
	return legacy, nil
}

func (a *MerkleAgentLocalStorage) Store(
	ctx context.Context,
	ep proto.MerkleEpno,
	h *proto.MerkleRootHash,
	r *proto.MerkleRoot,
	latest bool,
) error {
	m := NewMetaContext(ctx, a.g)

	if h == nil {
		return core.InternalError("hash must be non-nil")
	}
	if ep == 0 && r == nil {
		return core.InternalError("nothing to store")
	}
	if latest {
		if ep == 0 || ep > math.MaxInt64 || r == nil {
			return core.InternalError("cannot store latest without root and valid epoch")
		}
		if v, err := r.GetV(); err != nil || v != proto.MerkleRootVersion_V1 || r.V1().Epno != ep {
			return core.MerkleVerifyError("latest root does not match epoch")
		}
		// Even after cache eviction a competing writer must not repopulate
		// history with a different root for the pinned epoch.
		pinned, err := a.pinnedRoot(m)
		if err != nil {
			return err
		}
		if pinned != nil && pinned.V1().Epno == ep && pinned.V1() != r.V1() {
			return errImmutableConflict
		}
	}

	var rows []PutArg
	if ep > 0 {
		rows = append(rows, PutArg{
			Scope:     &a.hostID,
			Typ:       lcl.DataType_MerkleRootHashByEpno,
			Key:       merkleEpno{ep},
			Val:       h,
			Immutable: true,
		})
	}

	if r != nil {
		rows = append(rows, PutArg{
			Scope:     &a.hostID,
			Typ:       lcl.DataType_MerkleRootByHash,
			Key:       h,
			Val:       r,
			Immutable: true,
		})
	}

	// Finish the historical records before publishing the new checkpoint.
	// A failed publication can leave history but cannot advance the counter.
	if err := m.DbPutTx(DbTypeSoft, rows); err != nil || !latest {
		return err
	}
	return a.pinRoot(m, r)
}
