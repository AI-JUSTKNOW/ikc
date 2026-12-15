package agent

import (
	"testing"

	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/client/libyubi"
	"github.com/foks-proj/go-foks/lib/chains"
	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/proto/lcl"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/stretchr/testify/require"
)

func mockYubiContext(t *testing.T) libclient.MetaContext {
	t.Helper()
	m := libclient.NewMetaContextMain()
	t.Cleanup(m.Shutdown)
	seed, err := libyubi.NewMockYubiSeed()
	require.NoError(t, err)
	require.NotEmpty(t, seed)
	d, err := libyubi.AllocDispatch(seed)
	require.NoError(t, err)
	require.Equal(t, libyubi.BusTypeMock, d.GetBusType())
	m.G().SetYubiDispatch(d)
	return m
}

func TestIkcYubiSelection(t *testing.T) {
	m := mockYubiContext(t)
	c := AgentConn{g: m.G(), agent: &Agent{sessions: NewSessions()}}
	ctx := t.Context()
	id, err := c.NewSession(ctx, proto.UISessionType_Signup)
	require.NoError(t, err)
	defer func() { require.NoError(t, c.FinishSession(ctx, id)) }()
	devices, err := c.ListAllLocalYubiDevices(ctx, id)
	require.NoError(t, err)
	require.NotEmpty(t, devices)
	for _, invalid := range []uint64{uint64(len(devices)), ^uint64(0)} {
		t.Run("device", func(t *testing.T) {
			err := c.UseYubi(ctx, lcl.UseYubiArg{SessionId: id, Idx: invalid})
			require.ErrorContains(t, err, "index out of range")
		})
	}
	require.NoError(t, c.UseYubi(ctx, lcl.UseYubiArg{SessionId: id, Idx: 0}))
	sess, err := c.agent.sessions.Signup(id)
	require.NoError(t, err)
	sess.homeServer = &chains.Probe{} // Empty slots do not need a server lookup.
	selectSlot := func(typ proto.CryptosystemType, i uint64) error {
		_, err := c.PutYubiSlot(ctx, lcl.PutYubiSlotArg{
			SessionId: id, Typ: typ, Index: proto.NewYubiIndexWithEmpty(i),
		})
		return err
	}
	for _, typ := range []proto.CryptosystemType{proto.CryptosystemType_Classical, proto.CryptosystemType_PQKEM} {
		before := len(sess.activeYubiDevice.EmptySlots)
		require.Positive(t, before)
		t.Run("slot", func(t *testing.T) {
			require.ErrorContains(t, selectSlot(typ, uint64(before)), "index out of range")
			require.Equal(t, before, len(sess.activeYubiDevice.EmptySlots))
		})
		require.NoError(t, selectSlot(typ, 0))
		require.Len(t, sess.activeYubiDevice.EmptySlots, before-1)
	}
	require.NotEqual(t, sess.finalYubiInfo.Key.Slot, sess.finalYubiInfo.PqKey.Slot)
}

func TestIkcYubiRecoveryHint(t *testing.T) {
	m := mockYubiContext(t)
	d := m.G().YubiDispatch()
	ids, err := d.ListCards(m.Ctx())
	require.NoError(t, err)
	require.NotEmpty(t, ids)
	card, err := d.Explore(m.Ctx(), ids[0])
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(card.Keys), 2)
	primary, err := card.KeyAt(0)
	require.NoError(t, err)
	secondary := card.Keys[1]
	pqID, err := core.YubiIDtoYubiPQKeyID(secondary.Id)
	require.NoError(t, err)
	want := proto.YubiSlotAndPQKeyID{Slot: secondary.Slot, Id: *pqID}
	for _, tc := range []struct {
		name string
		slot proto.YubiSlot
	}{
		{"current", secondary.Slot},
		{"stale", primary.Key.Slot},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hint := want
			hint.Slot = tc.slot
			pq, err := loadYubiRecoveryPQ(m, primary, &hint)
			require.NoError(t, err)
			actual, err := pq.ExportToYubiSlotAndPQKey()
			require.NoError(t, err)
			require.Equal(t, want, *actual)
		})
	}
	t.Run("primary cannot be its own second key", func(t *testing.T) {
		primaryID, err := core.YubiIDtoYubiPQKeyID(primary.Key.Id)
		require.NoError(t, err)
		hint := proto.YubiSlotAndPQKeyID{Slot: primary.Key.Slot, Id: *primaryID}
		pq, err := loadYubiRecoveryPQ(m, primary, &hint)
		require.ErrorContains(t, err, "primary key")
		require.Nil(t, pq)
	})
	t.Run("unknown", func(t *testing.T) {
		hint := want
		hint.Id[0] ^= 1
		pq, err := loadYubiRecoveryPQ(m, primary, &hint)
		require.ErrorAs(t, err, new(core.KeyNotFoundError))
		require.Nil(t, pq)
	})
	t.Run("missing", func(t *testing.T) {
		pq, err := loadYubiRecoveryPQ(m, primary, nil)
		require.ErrorContains(t, err, "pq key hints not found")
		require.Nil(t, pq)
	})
}
