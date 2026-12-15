// Copyright (c) 2025 ne43, Inc.
// Licensed under the MIT License. See LICENSE in the project root for details.

package agent

import (
	"context"
	"errors"
	"time"

	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/lib/chains"
	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/proto/lcl"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/foks-proj/go-foks/proto/rem"
)

func (a *AgentConn) GetActiveUser(ctx context.Context) (proto.UserContext, error) {
	m := a.MetaContext(ctx)
	var zed proto.UserContext
	au, err := m.ActiveConnectedUser(nil)
	if err != nil {
		return zed, err
	}
	exp, err := au.Export()
	if err != nil {
		return zed, err
	}
	return *exp, nil
}

func (a *AgentConn) getVHostMgmtHost(
	m libclient.MetaContext,
	prb *chains.Probe,
	res *lcl.GetDefaultServerRes,
) error {
	var mgmtHost proto.TCPAddr
	err := prb.WithRegCli(m, func(cli rem.RegClient) error {
		var err error
		mgmtHost, err = cli.GetVHostMgmtHost(m.Ctx())
		return err
	})
	if err != nil {
		return err
	}

	pres, err := a.probe(m, mgmtHost, 0)
	res.Mgmt = &lcl.HostStatusPair{
		Host:   mgmtHost,
		Status: core.ErrorToStatus(err),
	}

	if err == nil {
		res.Mgmt.Host = pres.CanonicalAddr()
	}

	return nil

}

// The connection layer can wrap a local deadline in a ConnectError.
// Send the existing typed timeout status across the agent socket.
func discoveryError(m libclient.MetaContext, err error) error {
	if m.Ctx().Err() == context.DeadlineExceeded && core.IsTransportError(err) {
		return core.TimeoutError{}
	}
	return err
}

func (a *AgentConn) GetDefaultServer(
	ctx context.Context,
	arg lcl.GetDefaultServerArg,
) (
	lcl.GetDefaultServerRes,
	error,
) {
	var res lcl.GetDefaultServerRes
	sess := a.agent.SessionBase(arg.SessionId)
	if sess == nil {
		return res, core.SessionNotFoundError(arg.SessionId)
	}

	// Simple signup and recovery omit the optional timeout. Apply the
	// agent's probe budget to the entire discovery, including metadata.
	m := a.MetaContext(ctx)
	timeout := arg.Timeout.Duration()
	if timeout <= 0 {
		timeout = m.G().Cfg().ProbeTimeout()
	}
	if timeout > 0 {
		var canc func()
		m, canc = m.WithContextTimeout(timeout)
		defer canc()
	}

	sess.defaultServer = nil
	def := m.G().Cfg().HostsProbe()
	prb, err := a.probe(m, def, 0)
	if errors.Is(err, core.NoDefaultHostError{}) {
		return res, nil
	}

	// A failed probe may have no verified public zone or canonical name.
	// Report the address attempted and keep the cause in the RPC status.
	if err != nil {
		res.BigTop.Host = def
		res.BigTop.Status = core.ErrorToStatus(discoveryError(m, err))
		return res, nil
	}

	res.BigTop.Host = prb.CanonicalAddr()
	tmpErr := a.getVHostMgmtHost(m, prb, &res)
	if tmpErr != nil {
		m.Warnw("getVHostMgmtHost", "err", tmpErr)
	}

	sess.defaultServer = prb
	return res, nil
}

func (c *AgentConn) PutServer(ctx context.Context, arg lcl.PutServerArg) (proto.RegServerConfig, error) {
	var ret proto.RegServerConfig
	sess, err := c.agent.sessions.Base(arg.SessionId)
	if err != nil {
		return ret, err
	}
	m := c.MetaContext(ctx)
	// A cached default skips the probe but still needs a live connection
	// to read registration settings. Bound both steps by the same budget.
	timeout := arg.Timeout.Duration()
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	m, cancel := m.WithContextTimeout(timeout)
	defer cancel()
	defPort := libclient.DefProbePort
	var prb *chains.Probe

	if arg.Server == nil {
		prb = sess.defaultServer
	} else {
		tmp, err := arg.Server.Portify(defPort)
		if err != nil {
			return ret, err
		}
		m.Infow("discover", "timeout", timeout.String(), "host", tmp)
		rootCAs, err := m.G().ProbeRootCAs(m.Ctx())
		if err != nil {
			return ret, err
		}
		prb, err = probe(m, 0, tmp, rootCAs)
		if err != nil {
			m.Infow("discover", "err", err)
			return ret, discoveryError(m, err)
		}
	}
	if prb == nil || prb.PublicZone() == nil {
		return ret, core.InternalError("no public zone found")
	}
	var cfg proto.RegServerConfig
	err = prb.WithRegCli(m, func(cli rem.RegClient) error {
		var err error
		cfg, err = cli.GetServerConfig(m.Ctx())
		return err
	})
	if err != nil {
		return ret, discoveryError(m, err)
	}
	// In case we need to debug a failed login, we hold onto the last registered server.
	m.G().SetLastServer(prb)
	sess.homeServer = prb
	sess.ssoCfg = cfg.Sso
	sess.regServerType = arg.Typ
	sess.hostType = cfg.Typ
	sess.icr = cfg.Icr // invite code regime
	return cfg, nil

}

func (c *AgentConn) ClearDeviceNag(ctx context.Context, val bool) error {
	m := c.MetaContext(ctx)
	au, err := m.ActiveConnectedUser(&libclient.ACUOpts{})
	if err != nil {
		return err
	}
	ucli, err := au.UserClient(m)
	if err != nil {
		return err
	}
	err = ucli.ClearDeviceNag(m.Ctx(), val)
	if err != nil {
		return err
	}
	return nil
}

func (c *AgentConn) GetUnifiedNags(
	ctx context.Context,
	arg lcl.GetUnifiedNagsArg,
) (
	lcl.UnifiedNagRes,
	error,
) {
	var ret lcl.UnifiedNagRes
	m := c.MetaContext(ctx)
	nm := libclient.NagMinder{
		WithRateLimit: arg.WithRateLimit,
		CliVersion:    arg.Cv,
	}
	err := nm.Run(m)
	if err != nil {
		return ret, err
	}
	ret.Nags = nm.GetResult()
	return ret, nil
}

func (c *AgentConn) SnoozeUpgradeNag(
	ctx context.Context,
	arg lcl.SnoozeUpgradeNagArg,
) error {
	m := c.MetaContext(ctx)
	return libclient.SnoozeVersionUpgrade(m,
		arg.Dur.Duration(),
		arg.Val,
	)
}

var _ lcl.GeneralInterface = (*AgentConn)(nil)
