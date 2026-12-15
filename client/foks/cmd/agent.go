// Copyright (c) 2025 ne43, Inc.
// Licensed under the MIT License. See LICENSE in the project root for details.

package cmd

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/foks-proj/go-foks/client/agent"
	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/lib/chains"
	"github.com/foks-proj/go-foks/lib/core"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/spf13/cobra"

	_ "net/http/pprof"
)

type AgentCmdConfig struct {
	daemonize              bool
	profile                string
	yubiManagementBackup   bool
	noYubiManagementBackup bool
}

func agentCmd(m libclient.MetaContext) *cobra.Command {
	var acfg AgentCmdConfig
	cmd := &cobra.Command{
		Use:   "agent",
		Short: "Run the local agent and verify a server profile",
		Long: `Keep the agent running while you use the vault in another terminal.
Verify client.json with your operator before use. It selects a server and
its trusted certificates. The agent reads it from your working directory
on each start. It does not install a service or save the profile.`,
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, arg []string) error {
			return RunAgent(m, cmd, &acfg, arg)
		},
	}
	cmd.Flags().BoolVarP(&acfg.daemonize, "daemon", "d", false, "legacy flag. The agent stays in the foreground")
	cmd.Flags().BoolVar(&acfg.yubiManagementBackup, "yubikey-management-backup", false, "upload the encrypted PIV management key to the server while this agent runs (opt-in)")
	cmd.Flags().BoolVar(&acfg.noYubiManagementBackup, "no-yubikey-management-backup", false, "legacy no-op flag; PIV management key server backup is disabled by default")
	cmd.Flags().StringVar(&acfg.profile, "profile", "", "verify the server in a public client.json file before serving")
	return cmd
}

type AgentCmd struct {
	services *proto.PublicServices
	agent    *agent.Agent
	sock     net.Listener
}

// Authenticate the caller before reading any RPC, including connections
// queued between bind and chmod. Standalone mode uses an in-process pipe.
type agentListener struct{ net.Listener }

func (l agentListener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	if err := libclient.CheckAgentPeer(conn); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return conn, nil
}

func RunAgent(m libclient.MetaContext, cmd *cobra.Command, acfg *AgentCmdConfig, arg []string) error {
	m.G().SetName("agent")
	var a AgentCmd
	if acfg.yubiManagementBackup && acfg.noYubiManagementBackup {
		return ArgsError("cannot combine --yubikey-management-backup with --no-yubikey-management-backup")
	}
	if acfg.yubiManagementBackup {
		m.G().EnableYubiManagementBackup()
	} else if acfg.noYubiManagementBackup {
		m.G().DisableYubiManagementBackup()
		m.G().Cfg().DisableYubiManagementBackup()
	}
	if cmd.Flags().Changed("profile") {
		for _, name := range []string{"daemon", "standalone", "config", "hosts-probe", "hosts-beacon", "probe-root-cas", "dns-aliases"} {
			if cmd.Flags().Changed(name) {
				return fmt.Errorf("cannot combine --profile with --%s", name)
			}
		}
		services, err := m.G().UseServerProfile(acfg.profile)
		if err != nil {
			return err
		}
		a.services = services
	}
	return a.Run(m)
}

func (a *AgentCmd) verifyProfile(m libclient.MetaContext) error {
	cfg := m.G().Cfg()
	aliases, err := cfg.GetDNSAliases()
	if err != nil || aliases != nil || cfg.HostsBeacon() != "" {
		return errors.New("cannot combine --profile with local DNS aliases or a beacon")
	}
	user, err := libclient.LoadCurrentUserFromDB(m)
	if err != nil && !errors.Is(err, core.RowNotFoundError{}) {
		return err
	}
	arg := chains.ProbeArg{Addr: a.services.Probe, Timeout: cfg.ProbeTimeout(), Fresh: true}
	if user != nil {
		arg.HostID = user.Fqu.HostID
	}
	_, err = m.Probe(arg)
	if core.IsCertVerifyError(err) {
		return errors.New("server discovery failed. Verify the server certificate and client profile with your operator")
	}
	if err != nil {
		return fmt.Errorf("server discovery failed: %w", err)
	}
	return nil
}

func (a *AgentCmd) reportReady(m libclient.MetaContext) error {
	if m.G().Cfg().JSONOutput() {
		return JSONOutput(m, *a.services)
	}
	s := a.services
	term := m.G().UIs().Terminal
	term.Printf("ikc agent ready for %s\n", s.Probe)
	term.Printf("Registration    %s\nAccounts        %s\nVault           %s\nMerkle queries  %s\n", s.Reg, s.User, s.KvStore, s.MerkleQuery)
	switch user := m.G().ActiveUser(); {
	case user == nil:
		name := libclient.CLIName()
		term.Printf("In another terminal, choose one option.\n")
		term.Printf("For a new software account, run `%s quickstart`. This agent is ready. Verify the addresses before step 2.\n", name)
		term.Printf("For recovery with a phrase, run `%s backup use`.\n", name)
		term.Printf("For a new YubiKey account, run `%s signup --require-yubikey` on a dedicated test key with two empty PIV slots.\n", name)
	case user.InfoCopy().YubiInfo != nil:
		term.Printf("In another terminal, run `%s yubikey unlock --prompt-pin`.\n", libclient.CLIName())
		term.Printf("Then run `%s vault unlock` to open your vault.\n", libclient.CLIName())
	default:
		term.Printf("In another terminal, run `%s vault --help` for vault commands.\n", libclient.CLIName())
	}
	return nil
}

func socketFileCheck(f core.Path, full core.Path) (bool, error) {
	stat, err := f.Stat()
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, core.SocketError{Msg: err.Error(), Path: full}
	}
	if stat.IsDir() {
		return false, core.SocketError{Msg: "socket file is a directory", Path: full}
	}
	return true, nil
}

// doListen checks if the socket file exists before listening on it. Existing
// sockets are further checked by attempting to connect to them. If no connection
// possible, the existing socket is removed. If a connection is possible, an error
// is raised.
func (a *AgentCmd) doListen(m libclient.MetaContext, f core.Path, full core.Path) error {
	exists, err := socketFileCheck(f, full)
	if err != nil {
		return err
	}
	if exists {
		conn, err := f.Dial()
		if err == nil {
			conn.Close()
			return core.SocketError{
				Msg:  "already in use",
				Path: full,
			}
		}
		m.Infow("doListen", "path", f, "action", "remote-stale")
		err = f.Remove()
		if err != nil {
			return err
		}
	}
	sock, err := f.Listen()
	if err != nil {
		return err
	}
	// Do not serve on a socket whose permissions we cannot restrict.
	err = f.Chmod(libclient.SocketFileMode)
	if err != nil {
		_ = sock.Close()
		return core.SocketError{Msg: err.Error(), Path: full}
	}
	a.sock = agentListener{Listener: sock}
	return nil
}

func (a *AgentCmd) bind(m libclient.MetaContext) error {
	file, err := m.G().Cfg().SocketFile()
	if err != nil {
		return err
	}
	err = libclient.MakePrivateParentDir(file)
	if err != nil {
		return err
	}
	m.Infow("bind", "socket", file)

	err = libclient.SocketDance(m, file,
		func(m libclient.MetaContext, f core.Path) error {
			return a.doListen(m, f, file)
		},
	)
	if err != nil {
		return err
	}

	return nil
}

func (a *AgentCmd) Cleanup(m libclient.MetaContext) error {
	if a.agent != nil {
		a.agent.Stop()
	}
	m.G().Shutdown()
	return nil
}

func (a *AgentCmd) awaitShutdown(m libclient.MetaContext) error {
	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc,
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT,
	)
	defer signal.Stop(sigc)

	select {
	case s := <-sigc:
		m.Infow("shutdown", "signal", s)
	case <-a.agent.TriggerStopCh():
		m.Infow("shutdown", "which", "trigger")
	case <-a.agent.StopperFileCh():
		m.Infow("shutdown", "which", "stopper file")
	}

	return nil
}

func (a *AgentCmd) Run(m libclient.MetaContext) (err error) {
	m = m.WithLogTag("agent")
	err = m.Configure()
	if err != nil {
		return err
	}
	m.Infow("startup", "pid", os.Getpid())
	defer func() {
		tmp := a.Cleanup(m)
		if err == nil && tmp != nil {
			err = tmp
		}
	}()

	err = agent.InitTesting(m)
	if err != nil {
		return err
	}
	if a.services != nil {
		if err := a.verifyProfile(m); err != nil {
			return err
		}
	}

	asto, err := m.G().Cfg().AgentStartupTimeout()
	if err != nil {
		return err
	}
	err = m.LoadActiveUser(libclient.LoadActiveUserOpts{
		Timeout: asto,
	})
	if err != nil {
		m.Warnw("AgentCmd.Run", "stage", "LoadActiveUser", "err", err)
		err = nil
	}

	err = agent.InitDevTools(m)
	if err != nil {
		return err
	}

	err = a.bind(m)
	if err != nil {
		return err
	}

	a.agent = agent.NewAgent(m)

	m.Infow("serve")

	err = a.agent.ServeWithListener(m, a.sock)
	if err != nil {
		return err
	}
	if a.services != nil {
		if err := a.reportReady(m); err != nil {
			return err
		}
	}

	err = a.awaitShutdown(m)
	if err != nil {
		return err
	}

	return nil
}

func init() {
	AddCmd(agentCmd)
}
