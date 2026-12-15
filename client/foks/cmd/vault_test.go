package cmd

import (
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/lib/core"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/stretchr/testify/require"
)

type recordingTerminal struct{ strings.Builder }

func (r *recordingTerminal) Printf(format string, args ...any) {
	fmt.Fprintf(&r.Builder, format, args...)
}
func (r *recordingTerminal) OutputStream() io.WriteCloser      { return nil }
func (r *recordingTerminal) ErrorStream() libclient.IOStreamer { return nil }
func (r *recordingTerminal) IsOutputTTY() bool                 { return true }
func (r *recordingTerminal) ReadLine(string) (string, error)   { return "", io.EOF }

// ACC-05: the grant listing escapes non-ASCII runes, so a name stored by an
// earlier client with a hidden character looks different from a plain name.
func TestIkcVaultRuleDisplayEscapesHiddenRunes(t *testing.T) {
	user := proto.FQUser{Uid: core.RandomUID()}
	show := func(path proto.KVPath) string {
		var term recordingTerminal
		require.NoError(t, printVaultRule(&term, proto.VaultRule{Recipient: user, Path: path, Folder: true}))
		return term.String()
	}
	plain := show("/shop/dev")
	require.Contains(t, plain, "\t\"/shop/dev\"\t")
	for _, hidden := range []proto.KVPath{"/shop/dev\u034f", "/shop/dev\ufe0f", "/shop/dev\u3164", "/shop/dev\u2800"} {
		out := show(hidden)
		require.NotEqual(t, plain, out)
		require.Contains(t, out, "\t\"/shop/dev\\u")
		require.NotContains(t, out, string(hidden))
	}
}
