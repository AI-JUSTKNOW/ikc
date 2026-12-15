package libvault

import (
	"fmt"
	"strings"
	"testing"

	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/lib/vault"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIkcAccessReviewHiddenPathChars checks that validPath refuses
// new names with hidden or blank characters (ACC-05), that names stored by
// earlier clients stay readable, and that grant previews and listings
// escape every non-ASCII rune.
func TestIkcAccessReviewHiddenPathChars(t *testing.T) {
	// Format/control/NFD/traversal characters are rejected.
	for _, rejected := range []proto.KVPath{
		"/shop/\u200bdev",   // ZWSP (Cf)
		"/shop/\u200edev",   // LRM (Cf)
		"/shop/\u200fdev",   // RLM (Cf)
		"/shop/\u202edev",   // RLO (Cf)
		"/shop/\ufeffdev",   // BOM (Cf)
		"/shop/\u00a0dev",   // NBSP (Zs)
		"/shop/\tdev",       // TAB (Cc)
		"/shop/\x1b[31mdev", // ESC (Cc)
		"/shop/e\u0301/KEY", // NFD combining acute
		"/shop/dev/",        // trailing slash
		"/shop/dev/..",      // dot-dot
		"/shop/dev/.",       // dot
		"/shop//dev",        // empty segment
		"/shop/%2e%2e/dev",  // percent escape
		"/shop\\dev",        // backslash
	} {
		assert.False(t, validPath(rejected), "expected %q to be rejected", rejected)
	}

	// ACC-05: invisible or blank printable runes and space-padded segments
	// are refused for new names. Names that earlier clients stored stay
	// readable (storedPath), and every display escapes them.
	for _, tc := range []struct {
		name string
		path proto.KVPath
		raw  string
	}{
		{"combining grapheme joiner U+034F", "/shop/dev\u034f/URL", "\u034f"},
		{"variation selector U+FE00", "/shop/dev\ufe00/URL", "\ufe00"},
		{"variation selector U+FE0F", "/shop/dev\ufe0f/URL", "\ufe0f"},
		{"variation selector U+E0100", "/shop/dev\U000e0100/URL", "\U000e0100"},
		{"variation selector U+E01EF", "/shop/dev\U000e01ef/URL", "\U000e01ef"},
		{"mongolian variation selector U+180B", "/shop/dev\u180b/URL", "\u180b"},
		{"hangul choseong filler U+115F", "/shop/dev\u115f/URL", "\u115f"},
		{"hangul jungseong filler U+1160", "/shop/dev\u1160/URL", "\u1160"},
		{"hangul filler U+3164", "/shop/dev\u3164/URL", "\u3164"},
		{"halfwidth hangul filler U+FFA0", "/shop/dev\uffa0/URL", "\uffa0"},
		{"khmer inherent vowel U+17B4", "/shop/dev\u17b4/URL", "\u17b4"},
		{"braille pattern blank U+2800", "/shop/dev\u2800/URL", "\u2800"},
		{"space-only segment", "/ ", " "},
		{"space-only inner segment", "/shop/  /URL", " "},
		{"leading space in segment", "/shop/ dev/URL", " "},
		{"trailing space in segment", "/shop/dev /URL", " "},
		{"trailing space in last segment", "/shop/dev/URL ", " "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.False(t, validPath(tc.path), "validPath accepted %+q", tc.path)
			require.True(t, storedPath(tc.path), "an existing name %+q must stay readable", tc.path)
			for _, shown := range []string{fmt.Sprintf("%+q", tc.path), DisplayPath(tc.path)} {
				require.True(t, strings.HasPrefix(shown, `"`), "%s is not quoted", shown)
				if tc.raw != " " {
					require.NotContains(t, shown, tc.raw, "%s shows %U unescaped", shown, []rune(tc.raw)[0])
				}
			}
		})
	}

	// Visible names, including inner spaces and non-ASCII letters, remain
	// valid. Listings quote and escape the non-ASCII names.
	for path, shown := range map[proto.KVPath]string{
		"/shop/dev/URL":          "/shop/dev/URL",
		"/shop/my key/URL":       "/shop/my key/URL",
		"/shop/caf\u00e9/URL":    `"/shop/caf\u00e9/URL"`,
		"/shop/\u65e5\u672c/URL": `"/shop/\u65e5\u672c/URL"`,
	} {
		require.True(t, validPath(path), "validPath rejected %q", path)
		require.Equal(t, shown, DisplayPath(path))
	}

	// Confirm exact-byte isolation still holds: a folder grant on /shop/dev
	// does NOT match visually similar sibling paths.
	ws := core.RandomFQU().FQParty()
	user := proto.FQUser{HostID: ws.Host, Uid: core.RandomUID()}
	e := Edit{Secrets: map[proto.KVPath][]byte{
		"/shop/dev/URL":        []byte("real"),
		"/shop/DEV/URL":        []byte("case-sibling"),
		"/shop/dev-backup/URL": []byte("prefix-sibling"),
	}}
	rule := proto.VaultRule{Recipient: user, Path: "/shop/dev", Folder: true, List: true}
	got, err := e.expand(ws, 1, []proto.VaultRule{rule})
	require.NoError(t, err)
	require.Equal(t, map[proto.KVPath][]proto.VaultRule{"/shop/dev/URL": {rule}}, got)

	// A new secret or a new grant with a hidden character is refused.
	for _, hidden := range []proto.KVPath{"/shop/dev\u034f/URL", "/shop/dev /URL"} {
		withHidden := Edit{Secrets: map[proto.KVPath][]byte{"/shop/dev/URL": []byte("real"), hidden: []byte("x")}}
		_, err = withHidden.expand(ws, 1, []proto.VaultRule{rule})
		require.ErrorIs(t, err, vault.ErrInvalid)
		_, err = e.expand(ws, 1, []proto.VaultRule{{Recipient: user, Path: hidden[:len(hidden)-4], Folder: true, List: true}})
		require.ErrorIs(t, err, vault.ErrInvalid)
	}

	// Confirm exact-grant on non-existent path or folder-grant on secret path fails.
	_, err = e.expand(ws, 1, []proto.VaultRule{{Recipient: user, Path: "/shop/dev/URL", Folder: true}})
	require.ErrorIs(t, err, vault.ErrInvalid)
	_, err = e.expand(ws, 1, []proto.VaultRule{{Recipient: user, Path: "/shop/dev", Folder: false}})
	require.ErrorIs(t, err, vault.ErrInvalid)
}

// ACC-05: an earlier client could store a name with a hidden character.
// The owner can still commit other changes, revoke the grant on it and
// delete it. Only new names with hidden characters are refused.
func TestIkcAccessReviewHiddenPathLegacyNames(t *testing.T) {
	ws := core.RandomFQU().FQParty()
	user := proto.FQUser{HostID: ws.Host, Uid: core.RandomUID()}
	const legacy proto.KVPath = "/shop/dev\u034f/URL"
	const legacyFolder proto.KVPath = "/shop/dev "
	legacyRule := proto.VaultRule{Recipient: user, Path: legacy, List: true}
	folderRule := proto.VaultRule{Recipient: user, Path: legacyFolder, Folder: true, List: true}
	loaded := func() Edit {
		return Edit{
			Secrets: map[proto.KVPath][]byte{
				"/shop/dev/URL": []byte("real"), legacy: []byte("legacy"), legacyFolder + "/URL": []byte("padded"),
			},
			Rules:       []proto.VaultRule{legacyRule, folderRule},
			stored:      map[proto.KVPath]bool{legacy: true, legacyFolder + "/URL": true},
			storedRules: []proto.VaultRule{legacyRule, folderRule},
		}
	}

	// Commit unrelated changes with the legacy names in place.
	e := loaded()
	got, err := e.expand(ws, 1, e.Rules)
	require.NoError(t, err)
	require.Equal(t, []proto.VaultRule{legacyRule}, got[legacy])
	require.Equal(t, []proto.VaultRule{folderRule}, got[legacyFolder+"/URL"])

	// Revoke each grant, then delete each secret.
	e = loaded()
	_, err = e.expand(ws, 1, []proto.VaultRule{folderRule})
	require.NoError(t, err)
	_, err = e.expand(ws, 1, nil)
	require.NoError(t, err)
	delete(e.Secrets, legacy)
	delete(e.Secrets, legacyFolder+"/URL")
	_, err = e.expand(ws, 1, nil)
	require.NoError(t, err)

	// A new name with a hidden character is refused next to them. The
	// same change with a visible name succeeds.
	e = loaded()
	e.Secrets["/shop/new/URL"] = []byte("new")
	_, err = e.expand(ws, 1, append(e.Rules, proto.VaultRule{Recipient: user, Path: "/shop/new", Folder: true}))
	require.NoError(t, err)
	e = loaded()
	e.Secrets["/shop/dev\u2800/URL"] = []byte("new")
	_, err = e.expand(ws, 1, e.Rules)
	require.ErrorIs(t, err, vault.ErrInvalid)
	e = loaded()
	_, err = e.expand(ws, 1, append(e.Rules, proto.VaultRule{Recipient: user, Path: "/shop/dev\ufe0f", Folder: true}))
	require.ErrorIs(t, err, vault.ErrInvalid)

	// Reads and listings look up the stored names with the old grammar.
	for _, path := range []proto.KVPath{legacy, legacyFolder, legacyFolder + "/URL"} {
		require.True(t, storedPath(path))
		require.False(t, validPath(path))
	}
}

// ACC-05: existing secrets and unchanged grants on legacy hidden-character
// paths stay usable (read, update, revoke, delete), but adding a new
// recipient or widening a grant on those paths must fail in libvault too.
func TestIkcAccessReviewHiddenPathLegacyGrantRestriction(t *testing.T) {
	ws := core.RandomFQU().FQParty()
	existing := proto.FQUser{HostID: ws.Host, Uid: core.RandomUID()}
	other := proto.FQUser{HostID: ws.Host, Uid: core.RandomUID()}
	const (
		legacy          proto.KVPath = "/shop/dev\u034f/URL"
		legacyUngranted proto.KVPath = "/shop/dev\u2800/KEY"
		legacyFolder    proto.KVPath = "/shop/dev "
	)
	exactRule := proto.VaultRule{Recipient: existing, Path: legacy, List: true, ListOnly: true, Expires: 100}
	folderRule := proto.VaultRule{Recipient: existing, Path: legacyFolder, Folder: true, Expires: 100}
	loaded := func() Edit {
		return Edit{
			Secrets: map[proto.KVPath][]byte{
				legacy:                []byte("legacy"),
				legacyUngranted:       []byte("ungranted"),
				legacyFolder + "/URL": []byte("padded"),
			},
			Rules:       []proto.VaultRule{exactRule, folderRule},
			stored:      map[proto.KVPath]bool{legacy: true, legacyUngranted: true, legacyFolder + "/URL": true},
			storedRules: []proto.VaultRule{exactRule, folderRule},
		}
	}

	// Unchanged legacy grants and secret value updates remain allowed.
	e := loaded()
	e.Secrets[legacy] = []byte("updated-value")
	got, err := e.expand(ws, 1, e.Rules)
	require.NoError(t, err)
	require.Equal(t, []proto.VaultRule{exactRule}, got[legacy])
	require.Equal(t, []proto.VaultRule{folderRule}, got[legacyFolder+"/URL"])

	// Revoking a legacy grant remains allowed.
	e = loaded()
	_, err = e.expand(ws, 1, []proto.VaultRule{folderRule})
	require.NoError(t, err)

	// Refused: adding a new recipient to an existing legacy secret or folder.
	for _, tc := range []struct {
		name  string
		rules []proto.VaultRule
	}{
		{
			name:  "new recipient on granted legacy secret",
			rules: []proto.VaultRule{exactRule, folderRule, {Recipient: other, Path: legacy}},
		},
		{
			name:  "new recipient on ungranted legacy secret",
			rules: []proto.VaultRule{exactRule, folderRule, {Recipient: other, Path: legacyUngranted}},
		},
		{
			name:  "new recipient on legacy folder",
			rules: []proto.VaultRule{exactRule, folderRule, {Recipient: other, Path: legacyFolder, Folder: true}},
		},
		{
			name: "widen ListOnly to value read",
			rules: []proto.VaultRule{
				{Recipient: existing, Path: legacy, List: true, ListOnly: false, Expires: 100},
				folderRule,
			},
		},
		{
			name: "widen folder grant with List",
			rules: []proto.VaultRule{
				exactRule,
				{Recipient: existing, Path: legacyFolder, Folder: true, List: true, Expires: 100},
			},
		},
		{
			name: "widen folder grant with Update",
			rules: []proto.VaultRule{
				exactRule,
				{Recipient: existing, Path: legacyFolder, Folder: true, Update: true, Expires: 100},
			},
		},
		{
			name: "extend expiry on legacy grant",
			rules: []proto.VaultRule{
				{Recipient: existing, Path: legacy, List: true, ListOnly: true, Expires: 200},
				folderRule,
			},
		},
		{
			name: "remove expiry on legacy grant",
			rules: []proto.VaultRule{
				exactRule,
				{Recipient: existing, Path: legacyFolder, Folder: true, Expires: 0},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := loaded()
			_, err := e.expand(ws, 1, tc.rules)
			require.ErrorIs(t, err, vault.ErrInvalid)
		})
	}
}
