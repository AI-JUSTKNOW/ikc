package libvault

import (
	"testing"
	"time"

	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/lib/vault"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/keybase/clockwork"
	"github.com/stretchr/testify/require"
)

func TestIkcVaultListingExpiry(t *testing.T) {
	g := libclient.NewGlobalContext()
	end := time.Unix(1800000000, 0)
	clock := clockwork.NewFakeClockAt(end.Add(-time.Millisecond))
	g.SetClock(clock)
	user := core.RandomFQU().FQParty()
	s := &session{
		m:     libclient.NewMetaContext(t.Context(), g),
		actor: &core.SPSBoxer{Parent: user},
		check: func() error { return nil },
	}
	entry := func(kind proto.VaultBoxType, list bool, until proto.Time) resource {
		return resource{entry: &proto.VaultEntry{Shares: []proto.VaultShare{{
			Recipient: user.Party, List: list, Expires: until, KeyBox: proto.VaultBox{T: kind},
		}}}}
	}
	d := &directory{byPath: map[proto.KVPath]resource{
		"/exact":  entry(proto.VaultBoxType_HYBRID, false, 0),
		"/always": entry(proto.VaultBoxType_HYBRID, true, 0),
		"/value":  entry(proto.VaultBoxType_HYBRID, true, proto.ExportTime(end)),
		"/name":   entry(proto.VaultBoxType_NAME, true, proto.ExportTime(end)),
	}}
	names := []proto.KVPath{"/name", "/always"}
	values := []proto.KVPath{"/always", "/value"}
	require.NoError(t, s.checkListing(d, names, false))
	require.NoError(t, s.checkListing(d, values, true))
	require.ErrorIs(t, s.checkListing(d, names, true), vault.ErrDenied)
	for _, read := range []bool{false, true} {
		require.ErrorIs(t, s.checkListing(d, []proto.KVPath{"/exact"}, read), vault.ErrDenied)
	}
	// Even the last session check can block before returning names.
	s.check = func() error { clock.Advance(time.Millisecond); return nil }
	require.ErrorIs(t, s.checkListing(d, names, false), vault.ErrExpired)
	require.ErrorIs(t, s.checkListing(d, values, true), vault.ErrExpired)
	require.NoError(t, s.checkListing(d, []proto.KVPath{"/always"}, true))
}
