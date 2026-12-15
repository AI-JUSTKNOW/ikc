// Copyright (c) 2025 ne43, Inc.
// Licensed under the MIT License. See LICENSE in the project root for details.

package cmd

import (
	"errors"
	"fmt"
	"time"

	"github.com/foks-proj/go-foks/client/agent"
	"github.com/foks-proj/go-foks/client/foks/cmd/ui"
	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/client/libyubi"
	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/proto/lcl"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/spf13/cobra"
)

type SignupCmdConfig struct {
	requireYubiKey bool
	promptPIN      bool
	noPIN          bool
}

func signupCmd(m libclient.MetaContext) *cobra.Command {
	var scfg SignupCmdConfig
	cmd := &cobra.Command{
		Use:   "signup",
		Short: "Create an account with an invitation",
		Long: `Confirm the server address and enter the invitation at the prompt.
Use --require-yubikey for interactive enrollment with a hardware key.
This mode stops if you cannot select a YubiKey and two empty key slots.
By default, --require-yubikey prompts for your current PIV PIN and protects
both new keys with that PIN. Use a non-default PIN of 6 to 8 digits on a
dedicated test key. The client leaves the PIN unchanged. Neither key requires
a touch. Pass --no-pin to opt out of PIN protection (not recommended).`,
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, arg []string) error {
			return RunSignup(m, cmd, &scfg, arg)
		},
	}
	cmd.Flags().BoolVar(&scfg.requireYubiKey, "require-yubikey", false, "require a YubiKey and prevent fallback to local device keys")
	cmd.Flags().BoolVar(&scfg.promptPIN, "prompt-pin", false, "compatibility flag; --require-yubikey now prompts for your current PIV PIN by default")
	cmd.Flags().BoolVar(&scfg.noPIN, "no-pin", false, "create YubiKey slots without PIV PIN protection (not recommended; requires --require-yubikey)")
	return cmd
}

type baseSignupProvisionState struct {
	cleanupFn func()
	sessId    proto.UISessionID
	gencli    lcl.GeneralClient
	cli       lcl.SignupClient
	usercli   lcl.UserClient
	ycli      lcl.YubiClient
	typ       proto.UISessionType
	sso       *proto.SSOConfig
	icr       proto.InviteCodeRegime
}

type signupState struct {
	baseSignupProvisionState
	requireYubiKey bool
	promptPIN      bool
}

func (s *signupState) pickExistingUser(m libclient.MetaContext) error {
	lst, err := s.usercli.GetExistingUsers(m.Ctx())
	if err != nil {
		return err
	}
	u, err := m.G().UIs().Signup.PickExistingUser(m, lst)
	if err != nil {
		return err
	}
	if u >= 0 {
		err = s.cli.LoginAs(m.Ctx(), lcl.LoginAsArg{SessionId: s.sessId, User: lst[u]})
		if err != nil {
			return err
		}
		return core.CancelSignupError{Stage: core.CancelSignupLoginInstead}
	}
	return nil
}

func (s *baseSignupProvisionState) init(m libclient.MetaContext) error {
	gcli, fn, err := m.G().ConnectToAgentCli(m.Ctx())
	if err != nil {
		return err
	}
	s.cleanupFn = fn
	s.cli = newClient[lcl.SignupClient](m, gcli)
	s.gencli = newClient[lcl.GeneralClient](m, gcli)
	s.usercli = newClient[lcl.UserClient](m, gcli)
	s.ycli = newClient[lcl.YubiClient](m, gcli)
	return nil
}

func (s *baseSignupProvisionState) startSession(m libclient.MetaContext) error {
	sess, err := s.gencli.NewSession(m.Ctx(), s.typ)
	if err != nil {
		return err
	}
	s.sessId = sess
	return nil
}

func (s *baseSignupProvisionState) cleanup(m libclient.MetaContext) {
	if !s.sessId.IsZero() {
		if err := s.gencli.FinishSession(m.Ctx(), s.sessId); err != nil {
			m.Warnw("cleanup", "err", err)
		}
	}
	if s.cleanupFn != nil {
		s.cleanupFn()
	}
}

func defaultServerError(server lcl.HostStatusPair) error {
	err := core.StatusToError(server.Status)
	if err == nil || server.Host.IsZero() {
		return err
	}
	return fmt.Errorf("server discovery failed for %q (%w)", server.Host, err)
}

func (s *baseSignupProvisionState) pickServer(m libclient.MetaContext) error {
	res, err := s.gencli.GetDefaultServer(m.Ctx(), lcl.GetDefaultServerArg{SessionId: s.sessId})
	if err != nil && errors.Is(err, core.NoDefaultHostError{}) {
		err = nil
	}
	if err != nil {
		return err
	}
	if err := defaultServerError(res.BigTop); err != nil {
		return err
	}
	def := proto.TCPAddr("n/a")
	if !res.BigTop.Host.IsZero() {
		def = res.BigTop.Host
	}
	discoverTimeout := 10 * time.Second
	srv, err := m.G().UIs().Signup.PickServer(m, def, discoverTimeout)
	if err != nil {
		return err
	}
	regCfg, err := s.gencli.PutServer(m.Ctx(), lcl.PutServerArg{
		SessionId: s.sessId,
		Server:    srv,
		Timeout:   proto.ExportDurationMilli(discoverTimeout),
	})
	if err != nil {
		return err
	}
	s.sso = regCfg.Sso
	s.icr = regCfg.Icr
	return nil
}

func (s *signupState) joinWaitList(m libclient.MetaContext) error {
	wlid, err := s.cli.JoinWaitList(m.Ctx(), s.sessId)
	if err != nil {
		return err
	}
	err = m.G().UIs().Signup.ShowWaitListID(m, wlid)
	if err != nil {
		return err
	}
	return nil
}

func (s *signupState) getInviteCode(m libclient.MetaContext) error {
	if s.sso != nil && s.sso.Active != proto.SSOProtocolType_None {
		return nil
	}

	for i := 0; i < 10; i++ {
		code, err := m.G().UIs().Signup.GetInviteCode(m, s.icr, i)

		if code == nil && err == (core.CancelSignupError{Stage: core.CancelSignupStageWaitList}) {
			tmp := s.joinWaitList(m)
			if tmp != nil {
				return tmp
			}
			return err
		}

		if err != nil {
			return err
		}

		if code == nil {
			return core.InternalError("unexpected nil code")
		}

		err = s.cli.PutInviteCode(m.Ctx(), lcl.PutInviteCodeArg{SessionId: s.sessId, InviteCode: *code})
		if err == nil {
			return nil
		}
		if !errors.Is(err, core.BadInviteCodeError{}) {
			return err
		}
	}
	return core.TooManyTriesError{}
}

func (s *signupState) pickPassphrase(m libclient.MetaContext) error {
	doit, err := s.cli.PromptForPassphrase(m.Ctx(), s.sessId)
	if err != nil {
		return err
	}
	if !doit {
		return nil
	}

	confirmedPp, err := pickNewPassphrase(m, 10, func(isConfirm bool, isRetry bool) (*proto.Passphrase, error) {
		return m.G().UIs().Signup.GetPassphrase(m, isConfirm, isRetry)
	})

	if err != nil {
		return err
	}
	if confirmedPp == nil {
		return nil
	}

	err = s.cli.PutPassphrase(m.Ctx(),
		lcl.PutPassphraseArg{
			SessionID:  s.sessId,
			Passphrase: *confirmedPp,
		},
	)
	if err != nil {
		return err
	}

	return nil
}

func (s *signupState) pickYubiDevice(m libclient.MetaContext) error {
	v, err := s.ycli.ListAllLocalYubiDevices(m.Ctx(), s.sessId)
	if err != nil {
		return err
	}
	return s.selectYubiDevice(m, v)
}

func (s *signupState) selectYubiDevice(m libclient.MetaContext, v []proto.YubiCardID) error {
	if len(v) == 0 {
		if s.requireYubiKey {
			return errors.New("signup requires a YubiKey. Connect a key and check the smart card service")
		}
		return nil
	}

	idx, err := m.G().UIs().Signup.PickYubiDevice(m, v, s.requireYubiKey)
	if err != nil {
		return err
	}

	if idx < 0 {
		if s.requireYubiKey {
			return errors.New("signup requires a YubiKey. Select a hardware key to continue")
		}
		return nil
	}

	if idx >= len(v) {
		return core.InternalError("selection is out-of-range")
	}

	err = s.ycli.UseYubi(m.Ctx(), lcl.UseYubiArg{SessionId: s.sessId, Idx: uint64(idx)})
	if err != nil {
		return err
	}
	return nil
}

func (s *signupState) getEmail(m libclient.MetaContext) error {
	if s.sso != nil && s.sso.Active != proto.SSOProtocolType_None {
		return nil
	}

	em, err := m.G().UIs().Signup.GetEmail(m)
	if err != nil {
		return err
	}
	err = s.cli.PutEmail(m.Ctx(), lcl.PutEmailArg{SessionId: s.sessId, Email: *em})
	if err != nil {
		return err
	}

	return nil
}

func (s *signupState) pickYubiSlot(m libclient.MetaContext) error {
	v, err := s.cli.ListYubiSlots(m.Ctx(), s.sessId)
	if err != nil {
		return err
	}
	if v.Device == nil {
		if s.requireYubiKey {
			return errors.New("signup requires a YubiKey. The selected key is unavailable")
		}
		return nil
	}
	if s.promptPIN && len(v.Device.EmptySlots) < 2 {
		return core.YubiError("PIN-protected signup requires two verified empty slots")
	}
	if len(v.Device.Keys)+len(v.Device.EmptySlots) < 2 {
		return core.YubiError("not enough slots available")
	}

	ui := m.G().UIs().Signup

	var pri *proto.YubiSlot
	devList := *v.Device

	// We need to pick 2 yubi slots --- one for the primary key, and one for the
	// post-quantum KEM key seed.
	for i := range 2 {

		if s.promptPIN {
			// A PIN policy applies at generation. Reusing an existing key
			// cannot add PIN protection.
			devList.Keys = nil
		}
		idx, err := ui.PickYubiSlot(m, devList, pri, s.requireYubiKey)

		if err != nil {
			return err
		}

		typ, err := idx.GetT()
		if err != nil {
			return err
		}
		if typ == proto.YubiIndexType_None {
			return core.CancelSignupError{Stage: core.CancelSignupPickYubiSlot}
		}

		if s.promptPIN && typ != proto.YubiIndexType_Empty {
			return core.YubiError("PIN-protected signup requires a new key")
		}

		cstyp := core.Sel(i == 0, proto.CryptosystemType_Classical, proto.CryptosystemType_PQKEM)

		res, err := s.cli.PutYubiSlot(
			m.Ctx(),
			lcl.PutYubiSlotArg{
				SessionId: s.sessId,
				Index:     idx,
				Typ:       cstyp,
			})

		if err != nil {
			return err
		}
		devList = res.Device
		pri = &res.ChosenSlot
	}

	return nil
}

func (s *signupState) protectSlots(m libclient.MetaContext) error {
	pin, err := (&yubiPinFlags{promptPin: true}).getPIN(m)
	if err != nil {
		return err
	}
	if pin == nil || libyubi.IsDefaultPIN(*pin) {
		return core.YubiDefaultPINError{}
	}
	_, err = s.ycli.InputPIN(m.Ctx(), lcl.InputPINArg{SessionId: s.sessId, Pin: *pin})
	if err != nil {
		return err
	}
	return s.ycli.ProtectKeyWithPIN(m.Ctx(), s.sessId)
}

func (s *baseSignupProvisionState) pickUsername(m libclient.MetaContext) error {
	if s.sso != nil && s.sso.Active != proto.SSOProtocolType_None {
		return nil
	}

	b, err := s.cli.IsUsernameServerAssigned(m.Ctx(), s.sessId)
	if err != nil {
		return err
	}
	if b {
		return nil
	}

	for range 10 {
		un, err := m.G().UIs().Signup.GetUsername(m)
		if err != nil {
			return err
		}
		err = s.cli.PutUsername(m.Ctx(), lcl.PutUsernameArg{SessionId: s.sessId, Username: *un})
		if err == nil {
			return nil
		}

		switch s.typ {
		case proto.UISessionType_Signup:
			if !errors.Is(err, core.NameInUseError{}) {
				return err
			}
		case proto.UISessionType_Provision:
			if !errors.Is(err, core.UserNotFoundError{}) {
				return err
			}
		}
	}
	return nil
}

func (s *baseSignupProvisionState) pickDeviceName(m libclient.MetaContext) error {
	name, err := m.G().UIs().Signup.GetDeviceName(m)
	if err != nil {
		return err
	}
	err = s.cli.PutDeviceName(m.Ctx(), lcl.PutDeviceNameArg{SessionId: s.sessId, DeviceName: *name})
	if err != nil {
		return err
	}
	return nil
}

func (s *signupState) finish(m libclient.MetaContext) error {

	_, err := s.cli.Finish(m.Ctx(), s.sessId)
	if err != nil {
		return err
	}
	return nil
}

func (s *baseSignupProvisionState) startUI(m libclient.MetaContext) error {
	err := m.G().UIs().Signup.Begin(m)
	if err != nil {
		return err
	}
	return nil
}

func (s *baseSignupProvisionState) doSSOLogin(m libclient.MetaContext) error {
	if s.sso == nil {
		return nil
	}
	if s.sso.Active == proto.SSOProtocolType_None {
		return nil
	}
	if s.sso.Oauth2 == nil {
		return core.InternalError("SSO protocol is active but no OAuth2 config")
	}
	startRes, err := s.cli.SignupStartSsoLoginFlow(m.Ctx(), s.sessId)
	if err != nil {
		return err
	}
	err = m.G().UIs().Signup.ShowSSOLoginURL(m, startRes.Url)
	if err != nil {
		return err
	}
	waitRes, err := s.cli.SignupWaitForSsoLogin(m.Ctx(), s.sessId)
	if err != nil {
		return err
	}
	err = m.G().UIs().Signup.ShowSSOLoginResult(m, waitRes)
	if err != nil {
		return err
	}
	return nil
}

func (s *signupState) runSimpleUI(m libclient.MetaContext) (err error) {
	err = s.init(m)
	if err != nil {
		return err
	}
	defer s.cleanup(m)

	err = s.startUI(m)
	if err != nil {
		return err
	}

	err = s.startSession(m)
	if err != nil {
		return err
	}

	err = s.pickExistingUser(m)
	if err != nil {
		return err
	}

	err = s.pickYubiDevice(m)
	if err != nil {
		return err
	}

	err = s.pickPassphrase(m)
	if err != nil {
		return err
	}

	err = s.pickServer(m)
	if err != nil {
		return err
	}

	err = s.doSSOLogin(m)
	if err != nil {
		return err
	}

	err = s.getEmail(m)
	if err != nil {
		return err
	}

	err = s.getInviteCode(m)
	if err != nil {
		return err
	}

	err = s.pickYubiSlot(m)
	if err != nil {
		return err
	}

	err = s.pickUsername(m)
	if err != nil {
		return err
	}

	err = s.pickDeviceName(m)
	if err != nil {
		return err
	}

	if s.promptPIN {
		if err := s.protectSlots(m); err != nil {
			return err
		}
	}
	err = s.finish(m)
	if err != nil {
		return err
	}

	warnIfNoiseFileSKM(m, s.usercli)
	return nil
}

func warnTerminal(m libclient.MetaContext, format string, args ...any) {
	term := m.G().UIs().Terminal
	if term == nil {
		return
	}
	if es := term.ErrorStream(); es != nil {
		_, _ = fmt.Fprintf(es, format, args...)
		return
	}
	term.Printf(format, args...)
}

func noiseFileStorageWarning() string {
	return fmt.Sprintf(
		"WARNING: this software device key is stored on disk without a passphrase (masked with a local .noise file in the same directory). Anyone who can read the local config directory or an offline disk copy can recover the key. Run `%s passphrase set` (or use a YubiKey) to protect it at rest.\n",
		libclient.CLIName(),
	)
}

func warnIfNoiseFileSKM(m libclient.MetaContext, cli lcl.UserClient) {
	if m.G().Cfg().JSONOutput() {
		return
	}
	// Never call SkmInfo on a YubiKey or non-device account: LoadSkkm mutates
	// u.skmm even on failure, which breaks subkey mTLS selection for YubiKeys.
	u, err := cli.ActiveUser(m.Ctx())
	if err != nil || u.Info.YubiInfo != nil || u.Info.KeyGenus != proto.KeyGenus_Device {
		return
	}
	bun, err := cli.SkmInfo(m.Ctx())
	if err != nil {
		return
	}
	typ, err := bun.GetT()
	if err != nil || typ != proto.SecretKeyStorageType_ENC_NOISE_FILE {
		return
	}
	warnTerminal(m, "%s", noiseFileStorageWarning())
}

func warnIfNoiseFileSKMAgent(m libclient.MetaContext) {
	if m.G().Cfg().JSONOutput() {
		return
	}
	gcli, cleanup, err := m.G().ConnectToAgentCli(m.Ctx())
	if err != nil {
		return
	}
	defer cleanup()
	warnIfNoiseFileSKM(m, newClient[lcl.UserClient](m, gcli))
}

func newSignupState() *signupState {
	return &signupState{
		baseSignupProvisionState: baseSignupProvisionState{
			typ: proto.UISessionType_Signup,
		},
	}
}

func RunSignup(m libclient.MetaContext, cmd *cobra.Command, scfg *SignupCmdConfig, arg []string) error {
	if scfg.promptPIN && !scfg.requireYubiKey {
		return ArgsError("--prompt-pin requires --require-yubikey")
	}
	if scfg.noPIN && !scfg.requireYubiKey {
		return ArgsError("--no-pin requires --require-yubikey")
	}
	if scfg.promptPIN && scfg.noPIN {
		return ArgsError("cannot combine --prompt-pin with --no-pin")
	}
	err := agent.Startup(m, agent.StartupOpts{})
	if err != nil {
		return err
	}

	if scfg.requireYubiKey && scfg.noPIN && !m.G().Cfg().JSONOutput() {
		warnTerminal(m, "WARNING: creating YubiKey PIV slots without PIN protection (--no-pin); keys can sign without unlocking with a PIN.\n")
	}

	if scfg.requireYubiKey || m.G().Cfg().SimpleUI() {
		ss := newSignupState()
		ss.requireYubiKey = scfg.requireYubiKey
		ss.promptPIN = scfg.requireYubiKey && !scfg.noPIN
		m.Infow("run", "ui", "promptUI")
		err = ss.runSimpleUI(m)
		if err == nil && scfg.requireYubiKey && !m.G().Cfg().JSONOutput() {
			m.G().UIs().Terminal.Printf("ikc account ready. Run `%s vault unlock` to open your vault.\n", cmd.Root().Name())
		}
	} else {
		m.Infow("run", "ui", "bubble")
		err = ui.RunModelForSessionType(m, proto.UISessionType_Signup)
		if err == nil {
			warnIfNoiseFileSKMAgent(m)
		}
	}

	if !scfg.requireYubiKey && err == (core.CancelSignupError{Stage: core.CancelSignupStageWaitList}) {
		m.Infow("didn't sign up, joined wait list")
		err = nil
	}
	if err != nil {
		return err
	}
	return nil
}

func init() {
	AddCmd(signupCmd)
}
