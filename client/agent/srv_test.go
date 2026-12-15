package agent

import (
	"context"
	"net"
	"os"
	"testing"
	"time"

	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/proto/lcl"
	"github.com/stretchr/testify/require"
)

// Hold the first client's reply until shutdown has closed the listener.
type drainListener struct {
	net.Listener
	writing chan struct{}
	closed  chan struct{}
}

func (l *drainListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil || l.writing == nil {
		return c, err
	}
	writing := l.writing
	l.writing = nil
	return &pendingReplyConn{c, writing, l.closed}, nil
}

func (l *drainListener) Close() error {
	err := l.Listener.Close()
	close(l.closed)
	return err
}

type pendingReplyConn struct {
	net.Conn
	writing chan struct{}
	closed  <-chan struct{}
}

func (c *pendingReplyConn) Write(p []byte) (int, error) {
	if c.writing != nil {
		close(c.writing)
		c.writing = nil
		<-c.closed
	}
	return c.Conn.Write(p)
}

func TestIkcAgentShutdown(t *testing.T) {
	m, cleanup := setupTestAgent(t)
	t.Cleanup(cleanup)
	t.Cleanup(m.Shutdown)
	t.Chdir(t.TempDir()) // Keep the Unix socket path short.
	ln, err := net.Listen("unix", "agent.sock")
	require.NoError(t, err)
	writing := make(chan struct{})
	l := &drainListener{ln, writing, make(chan struct{})}
	a := NewAgent(m)
	require.NoError(t, a.ServeWithListener(m, l))
	t.Cleanup(m.G().LogRotate().Stop)
	t.Cleanup(a.Stop)
	m.G().SetService(libclient.NewIPCAgent("agent.sock"))
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	connect := func() lcl.CtlClient {
		cli, closeConn, err := m.G().ConnectToAgentCli(ctx)
		require.NoError(t, err)
		t.Cleanup(closeConn)
		return libclient.NewRpcTypedClient[lcl.CtlClient](m, cli)
	}
	ping := connect()
	ctl := connect()
	pid := uint64(os.Getpid())
	pingDone := make(chan struct{})
	go func() {
		defer close(pingDone)
		got, err := ping.PingAgent(ctx)
		if err != nil || got != pid {
			t.Errorf("interrupted ping: pid=%d, err=%v", got, err)
		}
	}()
	select {
	case <-writing:
	case <-ctx.Done():
		t.Fatal("ping reply did not start")
	}

	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		select {
		case <-a.TriggerStopCh():
			a.Stop()
		case <-ctx.Done():
		}
	}()
	got, err := ctl.Shutdown(ctx)
	require.NoError(t, err)
	require.Equal(t, pid, got)
	<-pingDone
	// Keep both clients open. Agent shutdown must not depend on peer cleanup.
	select {
	case <-stopped:
		require.NoError(t, ctx.Err())
	case <-ctx.Done():
		t.Fatal("agent waited for idle clients after closing its listener")
	}
}
