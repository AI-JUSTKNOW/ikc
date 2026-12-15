// Copyright (c) 2025 ne43, Inc.
// Licensed under the MIT License. See LICENSE in the project root for details.

package cmd

import (
	"fmt"
	"strings"

	"github.com/foks-proj/go-foks/client/foks/cmd/ui"
	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/proto/lcl"
	proto "github.com/foks-proj/go-foks/proto/lib"
)

func PartingConsoleMessage(
	m libclient.MetaContext,
) error {
	err := DoUnifiedNags(m)
	// The parting nag is a courtesy, not part of the command: with the
	// server unreachable, failing here would sink a command whose real
	// work (possibly served offline) already succeeded.
	if core.IsTransportError(err) {
		m.Infow("PartingConsoleMessage", "err", err,
			"note", "server unreachable; skipping nags")
		return nil
	}
	if err != nil {
		return err
	}
	return nil
}

func checkUnifiedNags(m libclient.MetaContext, withRateLimit bool) (*lcl.UnifiedNagRes, error) {
	gcli, cleanFn, err := m.G().ConnectToAgentCli(m.Ctx())
	if err != nil {
		return nil, err
	}
	defer cleanFn()
	cli := lcl.GeneralClient{Cli: gcli, ErrorUnwrapper: core.StatusToError}

	info, err := cli.GetUnifiedNags(m.Ctx(), lcl.GetUnifiedNagsArg{
		WithRateLimit: withRateLimit,
		Cv: proto.ClientVersionExt{
			Vers:            core.CurrentSoftwareVersion,
			LinkerVersion:   libclient.LinkerVersion,
			LinkerPackaging: libclient.LinkerPackaging,
		},
	})
	if err != nil {
		return nil, err
	}
	return &info, nil
}

func DoUnifiedNags(m libclient.MetaContext) error {
	nags, err := checkUnifiedNags(m, true)
	if err != nil {
		return err
	}
	for _, nag := range nags.Nags {
		err := doNag(m, nag)
		if err != nil {
			return err
		}
	}
	return nil
}

func doNag(m libclient.MetaContext, nag lcl.UnifiedNag) error {

	typ, err := nag.GetT()
	if err != nil {
		return err
	}
	switch typ {
	case lcl.NagType_ClientVersionClash:
		return doClientVersionClashNag(m, nag.Clientversionclash())
	case lcl.NagType_ClientVersionCritical:
		return doClientVersionCriticalNag(m, nag.Clientversioncritical())
	case lcl.NagType_ClientVersionUpgradeAvailable:
		return doClientVersionUpgradeAvailable(m, nag.Clientversionupgradeavailable())
	case lcl.NagType_TooFewDevices:
		return doTooFewDevicesNag(m, nag.Toofewdevices())
	}
	return nil
}

func doClientVersionUpgradeAvailable(
	m libclient.MetaContext,
	n lcl.UpgradeNagInfo,
) error {
	es := m.G().UIs().Terminal.ErrorStream()
	isatty := es.IsATTY()
	msg := "A newer ikc client is available."
	if n.Server.Newest != nil {
		msg += fmt.Sprintf(" (your version: %s; latest version: %s)",
			n.Agent, n.Server.Newest,
		)
	}
	fmt.Fprintf(es, "%s\n",
		maybeRender(isatty, ui.WarningStyle.Render, msg),
	)
	fmt.Fprintf(es, "Run `%s notifications snooze-upgrade-nag` to hide this message for 14 days.\n", libclient.CLIName())
	return nil
}

func maybeRender(isAtty bool, hook func(...string) string, msg string) string {
	if !isAtty {
		return msg
	}
	return hook(msg)
}

func doClientVersionCriticalNag(
	m libclient.MetaContext,
	n lcl.UpgradeNagInfo,
) error {
	es := m.G().UIs().Terminal.ErrorStream()
	isatty := es.IsATTY()
	var parts []string
	crit := maybeRender(isatty, ui.BoldErrorStyle.Render, "Critical: ")
	parts = append(parts, crit)
	msg := maybeRender(isatty, ui.ErrorStyle.Render,
		"Upgrade your ikc client before continuing.",
	)
	parts = append(parts, msg)
	if n.Server.Newest != nil {
		msg = fmt.Sprintf(" (your version: %s; minimum version: %s; latest version: %s)",
			n.Agent,
			n.Server.Min,
			n.Server.Newest,
		)
		msg = maybeRender(isatty, ui.ErrorStyle.Render, msg)
		parts = append(parts, msg)
	}
	fmt.Fprintln(es, strings.Join(parts, ""))

	fmt.Fprintln(es, "Get the matching ikc client from your operator. Restart the agent after the upgrade.")
	return nil
}

func doClientVersionClashNag(
	m libclient.MetaContext,
	nag lcl.CliVersionPair,
) error {
	cmp := nag.Cli.Cmp(nag.Agent)
	es := m.G().UIs().Terminal.ErrorStream()
	isatty := es.IsATTY()
	var msg string
	warning := maybeRender(isatty, ui.BoldStyle.Render, "Warning")
	if cmp < 0 {
		msg = fmt.Sprintf("%s: update the CLI to match the local agent (%s < %s)",
			warning, nag.Cli, nag.Agent,
		)
	} else if cmp > 0 {
		msg = fmt.Sprintf("%s: restart the local agent with the matching client (%s > %s)",
			warning, nag.Cli, nag.Agent)
	} else {
		return nil
	}
	fmt.Fprintf(es, "%s\n",
		maybeRender(isatty, ui.WarningStyle.Render, msg),
	)
	return nil
}

func doTooFewDevicesNag(
	m libclient.MetaContext, dni lcl.DeviceNagInfo) error {
	es := m.G().UIs().Terminal.ErrorStream()
	isatty := es.IsATTY()

	fmt.Fprintln(es, maybeRender(isatty, ui.BoldErrorStyle.Render, "Account recovery warning"))
	fmt.Fprintln(es, "You have one active device. If you lose it, you can lose access to all your data.")
	fmt.Fprintln(es, "Your operator cannot recover your keys. Create a backup key or enroll a spare device.")
	fmt.Fprintf(es, "Run `%s key new`.\n", libclient.CLIName())
	fmt.Fprintf(es, "To dismiss this warning, run `%s notifications clear-device-nag`.\n", libclient.CLIName())

	return nil
}
