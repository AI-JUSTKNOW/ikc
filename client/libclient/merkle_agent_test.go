package libclient

import (
	"testing"

	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/lib/merkle"
	"github.com/foks-proj/go-foks/proto/lcl"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/stretchr/testify/require"
)

func TestIkcMerkleCheckpoint(t *testing.T) {
	ctx := t.Context()
	host := core.RandomHostID()
	root := func(ep proto.MerkleEpno) *proto.MerkleRoot {
		r := proto.NewMerkleRootWithV1(proto.MerkleRootV1{Epno: ep})
		return &r
	}
	first, next := root(10), root(11)
	open := func(t *testing.T, home string) *MerkleAgentLocalStorage {
		g := NewGlobalContext()
		g.Cfg().TestSetHomeCLIFlag(home)
		g.Cfg().TestSetLogTargets("stdout", "stderr")
		g.Cfg().TestSetTestingMode()
		require.NoError(t, g.Configure(ctx))
		t.Cleanup(g.Shutdown)
		for _, which := range []DbType{DbTypeHard, DbTypeSoft} {
			db, err := g.Db(ctx, which)
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, db.db.Close()) })
		}
		return NewMerkleAgentLocalStorage(g, host)
	}
	save := func(s *MerkleAgentLocalStorage, r *proto.MerkleRoot) error {
		var hash proto.MerkleRootHash
		if err := merkle.HashRoot(r, &hash); err != nil {
			return err
		}
		return s.Store(ctx, r.V1().Epno, &hash, r, true)
	}
	check := func(t *testing.T, s *MerkleAgentLocalStorage, want *proto.MerkleRoot) {
		t.Helper()
		got, err := s.GetLatestRootFromCache(ctx)
		require.NoError(t, err)
		require.Equal(t, want, got)
	}
	evict := func(t *testing.T, s *MerkleAgentLocalStorage) {
		t.Helper()
		soft, err := s.g.Db(ctx, DbTypeSoft)
		require.NoError(t, err)
		_, err = soft.db.Exec("DELETE FROM scoped_data")
		require.NoError(t, err)
	}

	for _, tc := range []struct {
		name  string
		which DbType
		table string
	}{
		{"history", DbTypeSoft, "scoped_data"},
		{"counter", DbTypeHard, "scoped_counters"},
		{"root", DbTypeHard, "scoped_data"},
	} {
		t.Run(tc.name+" interrupted", func(t *testing.T) {
			home := t.TempDir()
			s := open(t, home)
			require.NoError(t, save(s, first))
			db, err := s.g.Db(ctx, tc.which)
			require.NoError(t, err)
			_, err = db.db.Exec("CREATE TRIGGER interrupt BEFORE INSERT ON " + tc.table +
				" BEGIN SELECT RAISE(ABORT, 'interrupted write'); END;")
			require.NoError(t, err)
			require.ErrorContains(t, save(s, next), "interrupted write")
			reader := open(t, home)
			ep, _, err := reader.g.DbGetCounter(ctx, DbTypeHard, &host, lcl.DataType_MerkleLatestEpno)
			require.NoError(t, err)
			require.Equal(t, int64(10), ep)
			check(t, reader, first)
			_, err = db.db.Exec("DROP TRIGGER interrupt")
			require.NoError(t, err)
			require.NoError(t, save(s, next))
			check(t, reader, next)
		})
	}

	t.Run("competing writers", func(t *testing.T) {
		home := t.TempDir()
		a, b := open(t, home), open(t, home)
		require.NoError(t, save(a, first))
		other := proto.NewMerkleRootWithV1(proto.MerkleRootV1{Epno: 11, Time: 1})
		done := make(chan error, 1)
		go func() { done <- save(a, next) }()
		errB := save(b, &other)
		errA := <-done
		winner := next
		if errA != nil {
			winner = &other
			errA, errB = errB, errA
		}
		require.NoError(t, errA)
		require.ErrorIs(t, errB, errImmutableConflict)
		require.NoError(t, save(b, winner))
		check(t, a, winner)
		history, err := b.GetRootFromCache(ctx, 11)
		require.NoError(t, err)
		require.Equal(t, winner, history)
	})

	t.Run("cache eviction", func(t *testing.T) {
		home := t.TempDir()
		s := open(t, home)
		require.NoError(t, save(s, next))
		// A slow operation can finish after a newer root was published.
		require.NoError(t, save(s, first))
		evict(t, s)
		reader := open(t, home)
		agent := merkle.NewAgent(nil, reader, nil, host)
		err := merkle.CheckAndStoreLatestRoot(ctx, agent, first)
		require.ErrorIs(t, err, core.MerkleRollbackError{Have: 11, Saw: 10})
		check(t, reader, next)
		// A writer that already verified a competing response must not
		// replace the cached mapping when the soft rows disappear.
		other := proto.NewMerkleRootWithV1(proto.MerkleRootV1{Epno: 11, Time: 1})
		require.ErrorIs(t, save(reader, &other), errImmutableConflict)
		require.NoError(t, save(reader, next))
		history, err := reader.GetRootFromCache(ctx, 11)
		require.NoError(t, err)
		require.Equal(t, next, history)
	})

	t.Run("legacy counter", func(t *testing.T) {
		s := open(t, t.TempDir())
		var hash proto.MerkleRootHash
		require.NoError(t, merkle.HashRoot(first, &hash))
		require.NoError(t, s.Store(ctx, 10, &hash, first, false))
		ep := int64(10)
		require.NoError(t, s.g.DbPut(ctx, DbTypeHard, PutArg{
			Scope: &host, Typ: lcl.DataType_MerkleLatestEpno, Counter: &ep,
		}))
		check(t, s, first)
		evict(t, s)
		check(t, s, first)
		require.NoError(t, save(s, next))
		check(t, s, next)
	})

	t.Run("legacy counter without history", func(t *testing.T) {
		s := open(t, t.TempDir())
		ep := int64(11)
		require.NoError(t, s.g.DbPut(ctx, DbTypeHard, PutArg{
			Scope: &host, Typ: lcl.DataType_MerkleLatestEpno, Counter: &ep,
		}))
		agent := merkle.NewAgent(nil, s, nil, host)
		err := merkle.CheckAndStoreLatestRoot(ctx, agent, first)
		require.ErrorIs(t, err, core.MerkleRollbackError{Have: 11, Saw: 10})
		require.NoError(t, merkle.CheckAndStoreLatestRoot(ctx, agent, next))
		evict(t, s)
		check(t, s, next)
	})
}
