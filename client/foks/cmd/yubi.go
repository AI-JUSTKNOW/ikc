// Copyright (c) 2025 ne43, Inc.
// Licensed under the MIT License. See LICENSE in the project root for details.

package cmd

import (
	"strings"
	"unicode"

	"github.com/foks-proj/go-foks/client/agent"
	"github.com/foks-proj/go-foks/client/foks/cmd/ui"
	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/client/libyubi"
	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/lib/libterm"
	"github.com/foks-proj/go-foks/proto/lcl"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/spf13/cobra"
)

type yubiExploreFlags struct {
	serial int
	slot   int
	host   string
}

func addExploreFlags(cmd *cobra.Command, cfg *yubiExploreFlags) {
	cmd.Flags().StringVarP(&cfg.host, "host", "", "", "server for lookup with --slot and --serial")
	addSerialAndSlotFlags(cmd, cfg)
}

func addSerialAndSlotFlags(cmd *cobra.Command, cfg *yubiExploreFlags) {
	cmd.Flags().IntVarP(&cfg.serial, "serial", "", 0, "serial number of the selected YubiKey")
	cmd.Flags().IntVarP(&cfg.slot, "slot", "", 0, "primary PIV slot of the selected YubiKey")
}

func yubiUseCmd(m libclient.MetaContext, nm string, aliases []string, longExtra string) *cobra.Command {

	long := "Use a previously registered YubiKey on a new device.\nFor a PIN-protected key, use --serial, --slot and --prompt-pin. Specify the primary slot."
	if longExtra != "" {
		long += "\n" + longExtra
	}

	var provisionCfg yubiExploreFlags
	provision := &cobra.Command{
		Use:          nm,
		Aliases:      aliases,
		Short:        "use existing YubiKey on a new device",
		Long:         long,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, arg []string) error {
			return runYubiUse(m, cmd, &provisionCfg, arg)
		},
	}
	addExploreFlags(provision, &provisionCfg)
	provision.Flags().Bool("prompt-pin", false, "ask for the PIV PIN before using the specified serial and primary slot")
	return provision
}

type yubiSetPinOpts struct {
	serial int
	oldPin string
	newPin string
	oldPuk string
	newPuk string
}

func (o yubiSetPinOpts) runWizard() bool {
	return o.oldPin == "" && o.newPin == "" && o.oldPuk == "" && o.newPuk == "" && o.serial == 0
}

func checkPIN(p string) error {
	if len(p) > 0 && !proto.YubiPIN(p).IsValid() {
		return ArgsError("PIN must be 6-8 digits")
	}
	return nil
}

func checkPUK(p string) error {
	if len(p) > 0 && !proto.YubiPUK(p).IsValid() {
		return ArgsError("PUK must be 6-8 digits")
	}
	return nil
}

func (o yubiSetPinOpts) validate() error {
	if (o.newPin != "") != (o.newPuk != "") {
		return ArgsError("must provide both new-pin and new-puk")
	}
	if o.newPin != "" && o.serial == 0 {
		return ArgsError("must provide --serial with new-pin and --new-puk")
	}
	err := checkPIN(o.oldPin)
	if err != nil {
		return err
	}
	err = checkPIN(o.newPin)
	if err != nil {
		return err
	}
	err = checkPUK(o.oldPuk)
	if err != nil {
		return err
	}
	err = checkPUK(o.newPuk)
	if err != nil {
		return err
	}
	return nil
}

func yubiSetPinCmd(m libclient.MetaContext) *cobra.Command {
	var opts yubiSetPinOpts

	setPin := &cobra.Command{
		Use:     "set-pin-and-puk",
		Aliases: []string{"set-pin"},
		Short:   "set PIN for YubiKey",
		Long: libterm.MustRewrapSense(`Set the PIN for the YubiKey; also will set the PUK and management key.

Run with no arguments to use the wizard. Or supply --current-pin and --new-pin,
--current-puk and --new-puk to run without interactivity. Leaving --current-pin
and --current-puk empty will force use of factory defaults, in both cases.

The command will accept input (via flags or via wizard) to set the PIN and
PUK. The management key, if not already set, will be set to a random 24-byte
value. Record the displayed management key offline. The management key is
encrypted with your PIN and written to the YubiKey. Server backup of the
management key is disabled by default; start the agent with
--yubikey-management-backup to opt into encrypted server backup. Read on for
more details!

The PIN protects the sign and decryption operations for private keys stored on
the YubiKey. Users only have a few attempts (3) to successfully enter the PIN
before the YubiKey is locked. The PUK is used to unlock the YubiKey after it has
been locked. Users only have a few attempts (3) to successfully enter the PUK
before the PIN and PUK are locked. 

There is one more key called the "management key" that is used to change the PIN
and PUK and to change the retry limits mentioned above. The management key also
is required to generate new keys on the YubiKey. After this command, the
management key is encrypted with the PIN and written to the YubiKey, so that
only the PIN is required to retrieve the management key. There is still a
problem though. What happens if the user forgets the PIN, locking the key. Now
the management key is lost and we cannot create any further keys on the YubiKey.

If you explicitly opt in by starting the agent with --yubikey-management-backup,
the ikc client encrypts the management key with the user's latest per-user
key and sends it up to the server so you can recover the management key and reset
the PIN and PUK from another device on the account. Without that opt-in, keep an
offline copy of the management key or rely on a separate spare YubiKey / recovery
phrase. Whenever the per-user key rotates while server backup is opted in, the
management key is re-encrypted with the new per-user key and sent to the server.

Can I just set the PIN and not worry about the PUK or the management key? Would that
it were! If unset, the PUK and the management key will take on default values that
are known to the world. Knowing either one of these gives the ability to reset the PIN,
so setting the PIN without setting the PUK or the management key achieves nothing.

In the account protocol, "PUK" stands for "per-user key".
This is different from the YubiKey's version of "PUK", which stands for "PIN unblock key".
Unfortunate acronym collision!`, 0),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, arg []string) error {
			return runYubiSPP(m, cmd, arg, &opts)
		},
	}
	setPin.Flags().StringVar(&opts.oldPin, "current-pin", "", "current YubiKey PIN")
	setPin.Flags().StringVar(&opts.newPin, "new-pin", "", "new YubiKey PIN")
	setPin.Flags().StringVar(&opts.oldPuk, "current-puk", "", "current YubiKey PUK")
	setPin.Flags().StringVar(&opts.newPuk, "new-puk", "", "new YubiKey PUK")
	setPin.Flags().IntVar(&opts.serial, "serial", 0, "serial number of the YubiKey to set PIN for")
	return setPin
}

type yubiUnlockOpts struct {
	yubiPinFlags
}

func yubiUnlockCmd(m libclient.MetaContext) *cobra.Command {
	var opts yubiUnlockOpts
	unlock := &cobra.Command{
		Use:          "unlock",
		Short:        "unlock credentials with a YubiKey",
		Long:         "Unlock your account with a registered YubiKey. Use --prompt-pin to keep the PIN out of your shell history.",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, arg []string) error {
			return runYubiUnlock(m, cmd, arg, &opts)
		},
	}
	addPinFlags(unlock, &opts.yubiPinFlags)
	return unlock
}

type yubiPinFlags struct {
	pin       string
	promptPin bool
}

func addPinFlags(cmd *cobra.Command, cfg *yubiPinFlags) {
	cmd.Flags().StringVar(&cfg.pin, "pin", "", "supply the PIN as an argument (visible in shell history)")
	cmd.Flags().BoolVar(&cfg.promptPin, "prompt-pin", false, "interactive prompt for YubiKey PIN")
}

type yubiNewFlags struct {
	yubiExploreFlags
	yubiPinFlags
	pqSlot      int
	role        string
	name        string
	lockWithPin bool
	noPin       bool
}

func yubiNewCmd(m libclient.MetaContext) *cobra.Command {
	var newCfg yubiNewFlags
	new := &cobra.Command{
		Use:     "new",
		Aliases: []string{"create"},
		Short:   "Add a new YubiKey to a previously provisioned account",
		Long: `Add a YubiKey to a previously provisioned account. This command can reuse existing keys.
Newly generated keys require a PIV PIN by default. Supply --prompt-pin (or unlock the card first).
Pass --no-pin to create newly generated keys without PIN protection (not recommended).
For a separate recovery key with empty slots, use "yubikey add-spare".`,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, arg []string) error {
			return runYubiNew(m, cmd, &newCfg, arg)
		},
	}
	addSerialAndSlotFlags(new, &newCfg.yubiExploreFlags)
	addPinFlags(new, &newCfg.yubiPinFlags)
	new.Flags().StringVarP(&newCfg.role, "role", "", "o", "role to add the YubiKey to")
	new.Flags().StringVar(&newCfg.name, "name", "", "name for the YubiKey")
	new.Flags().IntVar(&newCfg.pqSlot, "pq-slot", 0, "slot to use for a PQ key seed")
	new.Flags().BoolVar(&newCfg.lockWithPin, "lock-with-pin", true, "require a PIV PIN for newly generated keys (default true)")
	new.Flags().BoolVar(&newCfg.noPin, "no-pin", false, "create newly generated keys without PIV PIN protection (not recommended)")

	return new
}

func yubiAddSpareCmd(m libclient.MetaContext) *cobra.Command {
	var cfg yubiExploreFlags
	var pqSlot int
	var name string
	var check bool
	cmd := &cobra.Command{
		Use:   "add-spare",
		Short: "Register a separate PIN-protected YubiKey for account recovery",
		Long: `Connect the unlocked owner YubiKey and a different YubiKey for recovery.
Choose two empty retired PIV slots on the spare. Run with --check first.
Without --check, enter the spare's existing PIN to create two permanent keys.
The new keys require a PIN and no touch. The spare gets full owner access.`,
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if cfg.serial <= 0 || cfg.slot <= 0 || pqSlot <= 0 || name == "" {
				return ArgsError("specify --name, --serial, --slot and --pq-slot for the spare")
			}
			spare := lcl.YubiSpare{
				Serial: proto.YubiSerial(cfg.serial),
				Slot:   proto.YubiSlot(cfg.slot),
				PqSlot: proto.YubiSlot(pqSlot),
				Name:   name,
			}
			opts := &agent.StartupOpts{NeedUser: true, NeedUnlockedUser: true}
			return quickStartLambda(m, opts, func(cli lcl.YubiClient) error {
				return runYubiAddSpare(m, cli, spare, check)
			})
		},
	}
	addSerialAndSlotFlags(cmd, &cfg)
	cmd.Flags().IntVar(&pqSlot, "pq-slot", 0, "second empty PIV slot for the PQ key seed")
	cmd.Flags().StringVar(&name, "name", "", "unique name for the recovery YubiKey")
	cmd.Flags().BoolVar(&check, "check", false, "verify the owner, device name and slots without prompting or writing keys")
	return cmd
}

func runYubiAddSpare(m libclient.MetaContext, cli lcl.YubiClient, spare lcl.YubiSpare, check bool) error {
	owner, err := cli.YubiCheckSpare(m.Ctx(), spare)
	if err != nil {
		return err
	}
	term := m.G().UIs().Terminal
	if term != nil {
		term.Printf("Owner verified. YubiKey ending in %04d has empty slots 0x%X and 0x%X.\n",
			spare.Serial%10000, spare.Slot, spare.PqSlot)
	}
	if check {
		if term != nil {
			term.Printf("No keys created.\n")
		}
		return nil
	}
	if term != nil {
		term.Printf("Enter the spare's PIN to create two permanent keys and grant full owner access.\n")
	}
	pin, err := (&yubiPinFlags{promptPin: true}).getPIN(m)
	if err != nil {
		return err
	}
	if libyubi.IsDefaultPIN(*pin) {
		return core.YubiDefaultPINError{}
	}
	err = cli.YubiAddSpare(m.Ctx(), lcl.YubiAddSpareArg{Spare: spare, Owner: owner, Pin: *pin})
	if err != nil {
		return err
	}
	if term != nil {
		term.Printf("Spare registered. Test recovery on a clean client with only the spare connected.\n")
	}
	return nil
}

type yubiRecoverCfg struct {
	mk     string
	newPin string
	newPuk string
	serial int
}

func yubiRecoverCmd(m libclient.MetaContext) *cobra.Command {
	var cfg yubiRecoverCfg
	recover := &cobra.Command{
		Use:     "recover",
		Aliases: []string{"recover-pin"},
		Short:   "Recover a locked YubiKey after PIN block",
		Long: `Recover a locked YubiKey after PIN block. The YubiKey gets locked
after 3 failed PIN attempts. You can unblock the YubiKey and reset your PIN
with the 24-byte "management key" via --management-key.

Server backup of the encrypted management key is opt-in (start the agent with
--yubikey-management-backup). Existing server backups remain readable; if you
omit --management-key and no server backup exists, recovery stops and asks you
to supply --management-key or enable backup before locking the key.`,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, arg []string) error {
			return runYubiRecover(m, cmd, arg, &cfg)
		},
	}
	recover.Flags().StringVar(&cfg.mk, "management-key", "", "management key to use for recovery (base62-encoded)")
	recover.Flags().StringVar(&cfg.newPin, "new-pin", "", "new YubiKey PIN")
	recover.Flags().StringVar(&cfg.newPuk, "new-puk", "", "new YubiKey PUK")
	recover.Flags().IntVar(&cfg.serial, "serial", 0, "serial number of the YubiKey to recover")
	return recover

}

func yubiCmd(m libclient.MetaContext) *cobra.Command {
	top := &cobra.Command{
		Use:          "yubikey",
		Aliases:      []string{"yubi"},
		Short:        "Manage YubiKeys and unlock credentials",
		Long:         "Manage YubiKeys and unlock credentials.",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, arg []string) error {
			return subcommandHelp(cmd, arg)
		},
	}

	use := yubiUseCmd(m, "use", []string{}, "This command is a synonym for `"+libclient.CLIName()+" key use-yubikey`.")
	top.AddCommand(use)

	var lsCfg yubiExploreFlags
	explore := &cobra.Command{
		Use:          "explore",
		Aliases:      []string{"ls"},
		Short:        "explore YubiKeys and slots",
		Long:         "Explore YubiKeys and slots and how they are used with your accounts",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, arg []string) error {
			return RunYubiExplore(m, cmd, &lsCfg, arg)
		},
	}
	addExploreFlags(explore, &lsCfg)
	top.AddCommand(explore)

	top.AddCommand(yubiUnlockCmd(m))
	top.AddCommand(yubiNewCmd(m))
	top.AddCommand(yubiAddSpareCmd(m))
	top.AddCommand(yubiSetPinCmd(m))
	top.AddCommand(yubiRecoverCmd(m))

	return top
}

type yubiSetPinState struct {
	opts      yubiSetPinOpts
	gencli    lcl.GeneralClient
	ycli      lcl.YubiClient
	sgcli     lcl.SignupClient
	cleanupFn func()
	sid       proto.UISessionID
	res       lcl.SetOrGetManagementKeyRes
}

func (s *yubiSetPinState) init(m libclient.MetaContext) error {
	gcli, fn, err := m.G().ConnectToAgentCli(m.Ctx())
	if err != nil {
		return err
	}
	s.gencli = newClient[lcl.GeneralClient](m, gcli)
	s.ycli = newClient[lcl.YubiClient](m, gcli)
	s.sgcli = newClient[lcl.SignupClient](m, gcli)

	s.cleanupFn = fn

	id, err := s.gencli.NewSession(m.Ctx(), proto.UISessionType_YubiSPP)
	if err != nil {
		return err
	}
	s.sid = id
	return nil
}

func (s *yubiSetPinState) cleanup(m libclient.MetaContext) error {
	err := s.gencli.FinishSession(m.Ctx(), s.sid)
	if err != nil {
		return err
	}
	if s.cleanupFn != nil {
		s.cleanupFn()
	}
	return nil
}

func (s *yubiSetPinState) setPIN(m libclient.MetaContext) error {
	err := s.ycli.ValidateCurrentPIN(m.Ctx(), lcl.ValidateCurrentPINArg{
		SessionId: s.sid,
		Pin:       proto.YubiPIN(s.opts.oldPin),
	})
	if err != nil {
		return err
	}
	return s.ycli.SetPIN(m.Ctx(), lcl.SetPINArg{
		SessionId: s.sid,
		Pin:       proto.YubiPIN(s.opts.newPin),
	})
}

func (s *yubiSetPinState) setPUK(m libclient.MetaContext) error {
	err := s.ycli.ValidateCurrentPUK(m.Ctx(), lcl.ValidateCurrentPUKArg{
		SessionId: s.sid,
		Puk:       proto.YubiPUK(s.opts.oldPuk),
	})
	if err != nil {
		return err
	}
	return s.ycli.SetPUK(m.Ctx(), lcl.SetPUKArg{
		SessionId: s.sid,
		New:       proto.YubiPUK(s.opts.newPuk),
	})
}

func (s *yubiSetPinState) setOrGetManagementKey(m libclient.MetaContext) error {
	res, err := s.ycli.SetOrGetManagementKey(m.Ctx(), s.sid)
	s.res = res
	if err != nil {
		return err
	}
	return nil
}

func (s *yubiSetPinState) putSerial(m libclient.MetaContext) error {

	cards, err := s.ycli.ListAllLocalYubiDevices(m.Ctx(), s.sid)
	if err != nil {
		return err
	}

	idx := -1
	for i, card := range cards {
		if card.Serial == proto.YubiSerial(s.opts.serial) {
			idx = i
			break
		}
	}
	if idx < 0 {
		return ArgsError("YubiKey not found")
	}

	return s.ycli.UseYubi(m.Ctx(), lcl.UseYubiArg{
		SessionId: s.sid,
		Idx:       uint64(idx),
	})
}

func (s *yubiSetPinState) run(m libclient.MetaContext) (err error) {

	err = s.init(m)
	if err != nil {
		return err
	}
	defer func() {
		tmp := s.cleanup(m)
		if err == nil && tmp != nil {
			err = tmp
		}
	}()

	err = s.putSerial(m)
	if err != nil {
		return err
	}

	err = s.setPIN(m)
	if err != nil {
		return err
	}

	err = s.setPUK(m)
	if err != nil {
		return err
	}

	err = s.setOrGetManagementKey(m)
	if err != nil {
		return err
	}

	return nil
}

func runYubiSPPSimple(m libclient.MetaContext, opts yubiSetPinOpts) error {
	state := yubiSetPinState{opts: opts}
	err := state.run(m)
	if err != nil {
		return err
	}
	return JSONOutput(m, state.res)
}

func runYubiSPP(m libclient.MetaContext, cmd *cobra.Command, arg []string, opts *yubiSetPinOpts) error {

	err := opts.validate()
	if err != nil {
		return err
	}
	if len(arg) > 0 {
		return ArgsError("no arguments are allowed")
	}

	err = agent.Startup(m, agent.StartupOpts{})
	if err != nil {
		return err
	}

	if opts.runWizard() {
		return ui.RunYubiSPP(m)
	}

	err = runYubiSPPSimple(m, *opts)
	if err != nil {
		return err
	}

	return nil
}

func runYubiNew(m libclient.MetaContext, cmd *cobra.Command, cfg *yubiNewFlags, arg []string) error {
	err := agent.Startup(m, agent.StartupOpts{NeedUser: true, NeedUnlockedUser: true})
	if err != nil {
		return err
	}

	rs := proto.RoleString(cfg.role)
	role, err := rs.Parse()
	if err != nil {
		return err
	}

	noName := (cfg.name == "")
	noSerial := (cfg.serial == 0)
	noSlot := (cfg.slot == 0)
	noPqSlot := (cfg.pqSlot == 0)

	pinp, err := cfg.getPIN(m)
	if err != nil {
		return err
	}
	var pin proto.YubiPIN
	if pinp != nil {
		if libyubi.IsDefaultPIN(*pinp) {
			return ArgsError("cannot use default PIN")
		}
		pin = *pinp
	}

	if cmd.Flags().Changed("lock-with-pin") && cfg.lockWithPin && cfg.noPin {
		return ArgsError("cannot combine --lock-with-pin with --no-pin")
	}
	lockWithPin := cfg.lockWithPin && !cfg.noPin

	if noName && noSerial && noSlot && noPqSlot {
		if pinp != nil || cfg.noPin || cmd.Flags().Changed("lock-with-pin") {
			return ArgsError("cannot specify --pin, --prompt-pin, --lock-with-pin or --no-pin without --name, --serial, --slot, and --pq-slot")
		}
		return ui.RunModelForSessionType(m, proto.UISessionType_YubiNew)
	}

	if noName {
		return ArgsError("must specify --name")
	}
	if noSerial {
		return ArgsError("must specify --serial")
	}
	if noSlot {
		return ArgsError("must specify --slot")
	}
	if noPqSlot {
		return ArgsError("must specify --pq-slot")
	}

	dn, dnn, err := core.FixAndNormalizeDeviceName(cfg.name)
	if err != nil {
		return err
	}

	dln := proto.DeviceLabelAndName{
		Label: proto.DeviceLabel{
			Name:       dnn,
			DeviceType: proto.DeviceType_YubiKey,
			Serial:     proto.FirstDeviceSerial,
		},
		Name: dn,
	}

	if !lockWithPin && !m.G().Cfg().JSONOutput() {
		warnTerminal(m, "WARNING: creating YubiKey PIV slots without PIN protection; keys can sign without unlocking with a PIN.\n")
	}

	err = withClient(m, func(cli lcl.YubiClient) error {
		return cli.YubiNew(m.Ctx(), lcl.YubiNewArg{
			Ss: proto.YubiSerialSlot{
				Serial: proto.YubiSerial(cfg.serial),
				Slot:   proto.YubiSlot(cfg.slot),
			},
			PqSlot:      proto.YubiSlot(cfg.pqSlot),
			Role:        *role,
			Dln:         dln,
			Pin:         pin,
			LockWithPin: lockWithPin,
		})
	})

	if err != nil {
		return err
	}

	return nil
}

func RunYubiExplore(m libclient.MetaContext, cmd *cobra.Command, cfg *yubiExploreFlags, arg []string) error {

	if cfg.host != "" && (cfg.slot == 0 || cfg.serial == 0) {
		return ArgsError("must specify -slot and -serial with host")
	}

	if cfg.slot != 0 && cfg.serial == 0 {
		return ArgsError("must specify -slot with -serial")
	}

	return quickStartLambda(m, nil, func(cli lcl.YubiClient) error {
		var out any
		var err error
		switch {
		case cfg.host == "" && cfg.slot == 0 && cfg.serial == 0:
			out, err = cli.YubiListAllCards(m.Ctx())
		case cfg.serial != 0 && cfg.slot == 0:
			out, err = cli.YubiListAllSlots(m.Ctx(), proto.YubiSerial(cfg.serial))
		case cfg.slot != 0 && cfg.serial != 0:
			out, err = cli.YubiMapSlotToUser(m.Ctx(), proto.YubiSerialSlotHost{
				Serial: proto.YubiSerial(cfg.serial),
				Slot:   proto.YubiSlot(cfg.slot),
				Host:   proto.TCPAddr(cfg.host),
			})
		default:
			return ArgsError("bad combination of flags")
		}
		if err != nil {
			return err
		}
		return JSONOutput(m, out)
	})
}

func (o *yubiPinFlags) getPIN(m libclient.MetaContext) (*proto.YubiPIN, error) {
	if !o.promptPin && o.pin == "" {
		return nil, nil
	}
	if o.promptPin && o.pin != "" {
		return nil, ArgsError("cannot combine --pin with --prompt-pin")
	}

	var pin proto.YubiPIN
	if o.promptPin {
		ui := m.G().UIs().PIN
		if ui == nil {
			return nil, core.CanceledInputError{}
		}
		tmp, err := ui.GetPIN(m)
		if err != nil {
			return nil, err
		}
		if tmp == nil || tmp.IsZero() {
			return nil, core.CanceledInputError{}
		}
		pin = *tmp
	} else {
		pin = proto.YubiPIN(o.pin)
	}
	if !pin.IsValid() {
		return nil, core.YubiBadPINFormatError{}
	}
	return &pin, nil
}

func runYubiUnlockPIN(m libclient.MetaContext, cli lcl.YubiClient, opts *yubiUnlockOpts) error {

	pin, err := opts.getPIN(m)
	if err != nil {
		return err
	}
	if pin == nil {
		return nil
	}

	// No session ID --> we grab the current yubi card out of the active user
	_, err = cli.InputPIN(m.Ctx(), lcl.InputPINArg{Pin: *pin})

	if err != nil {
		return err
	}

	return nil
}

func runYubiUnlock(m libclient.MetaContext, cmd *cobra.Command, arg []string, opts *yubiUnlockOpts) error {
	err := agent.Startup(m, agent.StartupOpts{NeedUser: true})
	if err != nil {
		return err
	}
	gcli, cleanFn, err := m.G().ConnectToAgentCli(m.Ctx())
	if err != nil {
		return err
	}
	defer cleanFn()

	cli := lcl.YubiClient{Cli: gcli, ErrorUnwrapper: core.StatusToError}

	err = runYubiUnlockPIN(m, cli, opts)
	if err != nil {
		return err
	}

	err = cli.YubiUnlock(m.Ctx())
	if err != nil {
		return err
	}

	return nil
}

// A clean home has no active user for "yubikey unlock". Bind the PIN
// prompt to the selected card and an existing slot before provisioning.
func promptProvisionPIN(m libclient.MetaContext, serial proto.YubiSerial, slot proto.YubiSlot) error {
	s := baseSignupProvisionState{typ: proto.UISessionType_YubiProvision}
	if err := s.init(m); err != nil {
		return err
	}
	defer s.cleanup(m)
	if err := s.startSession(m); err != nil {
		return err
	}
	cards, err := s.ycli.ListAllLocalYubiDevices(m.Ctx(), s.sessId)
	if err != nil {
		return err
	}
	for i, id := range cards {
		if id.Serial != serial {
			continue
		}
		if err := s.ycli.UseYubi(m.Ctx(), lcl.UseYubiArg{SessionId: s.sessId, Idx: uint64(i)}); err != nil {
			return err
		}
		v, err := s.cli.ListYubiSlots(m.Ctx(), s.sessId)
		if err != nil {
			return err
		}
		if v.Device == nil || !v.Device.Id.Eq(id) {
			return core.YubiError("selected YubiKey changed")
		}
		if _, err := v.Device.KeyAtSlot(slot); err != nil {
			return err
		}
		pin, err := (&yubiPinFlags{promptPin: true}).getPIN(m)
		if err != nil {
			return err
		}
		_, err = s.ycli.InputPIN(m.Ctx(), lcl.InputPINArg{SessionId: s.sessId, Pin: *pin})
		return err
	}
	return core.YubiError("card not found")
}

func runYubiUse(
	m libclient.MetaContext,
	cmd *cobra.Command,
	cfg *yubiExploreFlags,
	arg []string,
) error {
	err := agent.Startup(m, agent.StartupOpts{})
	if err != nil {
		return err
	}

	prompt, err := cmd.Flags().GetBool("prompt-pin")
	if err != nil {
		return err
	}
	if prompt {
		if cfg.serial <= 0 || cfg.slot <= 0 {
			return ArgsError("--prompt-pin requires --serial and --slot")
		}
		if err := promptProvisionPIN(m, proto.YubiSerial(cfg.serial), proto.YubiSlot(cfg.slot)); err != nil {
			return err
		}
	}
	switch {
	case cfg.serial != 0 && cfg.slot != 0:
		err = withClient(m, func(cli lcl.YubiClient) error {
			return cli.YubiProvision(m.Ctx(),
				proto.YubiSerialSlotHost{
					Serial: proto.YubiSerial(cfg.serial),
					Slot:   proto.YubiSlot(cfg.slot),
					Host:   proto.TCPAddr(cfg.host),
				},
			)
		})
	case cfg.serial == 0 && cfg.slot == 0 && cfg.host == "":
		err = ui.RunModelForSessionType(m, proto.UISessionType_YubiProvision)
	default:
		return ArgsError("bad combination of flags; --slot is required")
	}

	if err != nil {
		return err
	}

	return nil
}

func removeAllWhitespace(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
}

func runYubiRecoverSimpleUI(
	m libclient.MetaContext,
	serial proto.YubiSerial,
	pin proto.YubiPIN,
	puk proto.YubiPUK,
	mk *proto.YubiManagementKey,
) error {
	return withClient(m, func(cli lcl.YubiClient) error {
		return cli.RecoverManagementKey(
			m.Ctx(),
			lcl.RecoverManagementKeyArg{
				Serial: serial,
				Pin:    pin,
				Puk:    puk,
				Mk:     mk,
			},
		)
	})
}

func runYubiRecover(
	m libclient.MetaContext,
	cmd *cobra.Command,
	arg []string,
	cfg *yubiRecoverCfg,
) error {

	var mk *proto.YubiManagementKey
	if cfg.mk != "" {
		raw, err := core.B62Decode(removeAllWhitespace(cfg.mk))
		if err != nil {
			return core.BadArgsError("bad management key specified")
		}
		var tmp proto.YubiManagementKey
		if len(raw) != len(tmp) {
			return core.BadArgsError("bad management key specified; wrong length")
		}
		copy(tmp[:], raw)
		mk = &tmp
	}

	needUser := mk == nil

	err := agent.Startup(m, agent.StartupOpts{NeedUser: needUser, NeedUnlockedUser: needUser})
	if err != nil {
		return err
	}

	var pin proto.YubiPIN
	if cfg.newPin != "" {
		pin = proto.YubiPIN(cfg.newPin)
		if !pin.IsValid() {
			return core.BadArgsError("bad new PIN specified")
		}
	}
	var puk proto.YubiPUK
	if cfg.newPuk != "" {
		puk = proto.YubiPUK(cfg.newPuk)
		if !puk.IsValid() {
			return core.BadArgsError("bad new PUK specified")
		}
	}
	if pin.IsZero() != puk.IsZero() {
		return core.BadArgsError("must specify both new-pin and new-puk")
	}
	if !pin.IsZero() && cfg.serial == 0 {
		return core.BadArgsError("must specify --serial with new-pin and new-puk")
	}
	if !pin.IsZero() && !puk.IsZero() {
		serial := proto.YubiSerial(cfg.serial)
		return runYubiRecoverSimpleUI(m, serial, pin, puk, mk)
	}

	return core.BadArgsError("UI-wizard not implemented; please use CLI args")
}

func init() {
	AddCmd(yubiCmd)
}
