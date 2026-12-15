package agent

import (
	"context"
	"io"
	"net"
	"testing"
	"time"

	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/proto/lcl"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestIkcDefaultServerDiscovery(t *testing.T) {
	t.Setenv("FOKS_HOSTS_PROBE", "")
	t.Setenv("FOKS_PROBE_ROOT_CAS", "")
	m := libclient.NewMetaContextMain()
	defer m.G().Shutdown()
	cmd := &cobra.Command{}
	require.NoError(t, m.G().Setup(t.Context(), cmd))
	require.NoError(t, cmd.PersistentFlags().Set("timeout-probe", "1"))
	cfg := m.G().Cfg()
	cfg.TestSetHomeCLIFlag(t.TempDir())
	require.NoError(t, cfg.Configure(t.Context(), m))

	c := AgentConn{g: m.G(), agent: &Agent{sessions: NewSessions()}}
	id, err := c.NewSession(t.Context(), proto.UISessionType_Signup)
	require.NoError(t, err)
	defer func() { require.NoError(t, c.FinishSession(t.Context(), id)) }()
	arg := lcl.GetDefaultServerArg{SessionId: id}
	res, err := c.GetDefaultServer(t.Context(), arg)
	require.NoError(t, err)
	require.True(t, res.BigTop.Host.IsZero())
	require.NoError(t, core.StatusToError(res.BigTop.Status))

	// Keep the loopback port open without supplying a TLS handshake.
	ln, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err)
	defer ln.Close()
	host := proto.TCPAddr(ln.Addr().String())
	require.NoError(t, cmd.PersistentFlags().Set("hosts-probe", string(host)))
	t.Run("invalid trust roots", func(t *testing.T) {
		cfg.TestSetProbeRootCAs([]string{"---invalid certificate"})
		defer cfg.TestSetProbeRootCAs(nil)
		res, err := c.GetDefaultServer(t.Context(), arg)
		require.NoError(t, err)
		require.ErrorAs(t, core.StatusToError(res.BigTop.Status), new(core.TLSError))
		require.Equal(t, host, res.BigTop.Host)
	})
	t.Run("unresponsive host", func(t *testing.T) {
		// A caller deadline bounds the regression case. Discovery must
		// return its own configured timeout while the caller is still live.
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()
		res, err := c.GetDefaultServer(ctx, arg)
		require.NoError(t, ctx.Err())
		require.NoError(t, err)
		require.ErrorIs(t, core.StatusToError(res.BigTop.Status), core.TimeoutError{})
		require.Equal(t, host, res.BigTop.Host)

		// The failed probe must also release its connection. No handshake
		// response is sent, so only the agent can close the connection.
		require.NoError(t, ln.SetDeadline(time.Now().Add(time.Second)))
		peer, err := ln.Accept()
		require.NoError(t, err)
		defer peer.Close()
		require.NoError(t, peer.SetReadDeadline(time.Now().Add(time.Second)))
		n, err := io.Copy(io.Discard, peer)
		require.Positive(t, n, "discovery did not start a TLS handshake")
		require.NoError(t, err, "timed-out discovery left the TLS connection open")
	})
}
