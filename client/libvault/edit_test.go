package libvault

import (
	"math"
	"testing"

	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/lib/vault"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIkcVaultPathRules(t *testing.T) {
	ws := core.RandomFQU().FQParty()
	user := proto.FQUser{HostID: ws.Host, Uid: core.RandomUID()}
	const folder = "/shop/dev/db"
	const leaf = folder + "/URL"
	e := Edit{Secrets: map[proto.KVPath][]byte{
		leaf: {}, folder + "/child/key": {}, "/shop/dev/db2/URL": {},
		"/shop/dev/DB/URL": {}, "/blog/dev/db/URL": {}, "/shop/prod/db/URL": {},
	}}
	rule := proto.VaultRule{Recipient: user, Path: folder, Folder: true, Expires: 20}
	exact := proto.VaultRule{Recipient: user, Path: leaf, List: true, Update: true}
	got, err := e.expand(ws, 19, []proto.VaultRule{rule})
	require.NoError(t, err)
	require.Equal(t, map[proto.KVPath][]proto.VaultRule{leaf: {rule}, folder + "/child/key": {rule}}, got)
	got, err = e.expand(ws, 19, []proto.VaultRule{exact})
	require.NoError(t, err)
	require.Equal(t, map[proto.KVPath][]proto.VaultRule{leaf: {exact}}, got)
	_, err = e.expand(ws, 20, []proto.VaultRule{rule})
	require.ErrorIs(t, err, vault.ErrExpired)

	for _, path := range []proto.KVPath{
		"", "/", "shop/dev", "///shop", "/shop//dev", "/shop/./dev", "/shop/../dev",
		"/shop/dev/", "/shop\\dev", "/shop/\x00dev", "/shop/%2Fdev", "/shop/dev\n",
		"/shop/\xff", "/shop/e\u0301", "/shop/\u202edev",
	} {
		assert.False(t, validPath(path), "ambiguous path %q", path)
	}
	require.True(t, validPath("/shop/é"))
	require.True(t, validPath("/shop/开发/URL"))

	for _, rules := range [][]proto.VaultRule{
		{rule, exact}, {exact, rule}, {rule, rule},
		{{Recipient: user, Path: leaf, Folder: true}},
		{{Recipient: user, Path: leaf, ListOnly: true}},
		{{Recipient: user, Path: leaf, List: true, ListOnly: true, Update: true}},
		{{Recipient: user, Path: leaf + "/child", Folder: true}},
		{{Recipient: user, Path: "/unknown"}},
		{{Recipient: user, Path: leaf, Expires: math.MaxUint64}},
		{{Recipient: *ws.FQUser(), Path: leaf}},
		{{Recipient: core.RandomFQU(), Path: leaf}},
	} {
		_, err := e.expand(ws, 1, rules)
		assert.ErrorIs(t, err, vault.ErrInvalid, "rule %q must fail", rules[0].Path)
	}
	e.Secrets[folder] = []byte("a secret cannot also be a folder")
	_, err = e.expand(ws, 1, nil)
	require.ErrorIs(t, err, vault.ErrInvalid)
}
