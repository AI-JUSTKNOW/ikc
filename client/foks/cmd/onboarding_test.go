package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/foks-proj/go-foks/client/foks/cmd/ui"
	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/proto/lcl"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/foks-proj/go-snowpack-rpc/rpc"
	"github.com/stretchr/testify/require"
)

func onboardingHelp(t *testing.T, args ...string) string {
	t.Helper()
	return onboardingOutput(t, append(args, "--help")...)
}

func onboardingOutput(t *testing.T, args ...string) string {
	t.Helper()
	m := libclient.NewMetaContextMain()
	defer m.Shutdown()
	root := rootCmdSwissArmyKnife()
	cmds.init(m, root)
	require.NoError(t, m.Setup(root))
	ConfigureHelp(m, root)
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs(args)
	require.NoError(t, root.ExecuteContext(m.Ctx()))
	return out.String()
}

func TestIkcQuickstart(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USE_REAL_YUBIKEY", "0")
	args := []string{"--testing", "--test-kill-network", "--mock-yubi-seed", "00", "--home", home, "quickstart"}
	text := onboardingOutput(t, args...)
	require.Contains(t, text, "ikc signup --help")
	require.Contains(t, text, "hidden prompt")
	require.NotContains(t, text, "vault unlock")
	require.NotContains(t, text, "--show")
	for _, step := range []string{
		"ikc agent --profile ./client.json",
		"ikc --simple-ui signup",
		"Linux",
		"ikc passphrase set",
		"printf 'demo' | ikc vault create /shop/dev/API_KEY",
		"ikc vault list /shop/dev",
		"ikc vault get /shop/dev/API_KEY",
		"ikc ctl shutdown",
		"ikc agent --profile ./client.json",
		"ikc passphrase unlock",
	} {
		_, rest, found := strings.Cut(text, step)
		require.True(t, found, "missing or out-of-order step %q", step)
		text = rest
	}
	require.Contains(t, onboardingHelp(t), "ikc quickstart")
	require.Contains(t, onboardingHelp(t, "quickstart"), "offline")
	err := MainInner(append(args, "unexpected-value"), nil)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "unexpected-value")
	files, err := os.ReadDir(home)
	require.NoError(t, err)
	require.Empty(t, files)
}

func TestIkcFirstRun(t *testing.T) {
	t.Run("guide", func(t *testing.T) {
		text := onboardingHelp(t)
		for _, step := range []string{"agent --profile ./client.json", "signup --require-yubikey --prompt-pin", "vault unlock", "vault --help"} {
			require.Contains(t, text, "ikc "+step)
		}
		require.Equal(t, 1, strings.Count(text, "\n  help "))
		require.NotContains(t, text, "foks ")
	})
	t.Run("agent", func(t *testing.T) {
		help := onboardingHelp(t, "agent")
		require.Contains(t, help, "--profile")
		require.Contains(t, help, "--yubikey-management-backup")
		require.Contains(t, help, "--no-yubikey-management-backup")
		require.Contains(t, libclient.ErrToStringCLI(core.AgentConnectError{Path: "/test/socket"}), "ikc agent --profile")
	})
	t.Run("signup", func(t *testing.T) {
		help := onboardingHelp(t, "signup")
		require.Contains(t, help, "--require-yubikey")
		require.Contains(t, help, "--prompt-pin")
		require.Contains(t, help, "--no-pin")
	})
	t.Run("next steps", func(t *testing.T) {
		text := ui.NextStepsTable(ui.NextStepsTableOpts{Header: true})
		require.Contains(t, text, "ikc vault unlock")
		require.Contains(t, text, "YubiKey session")
		require.Contains(t, text, "ikc vault --help")
		require.Contains(t, text, "ikc key new")
		require.Contains(t, text, "ikc yubikey add-spare --help")
		require.NotContains(t, text, "kv put")
		require.NotContains(t, text, "admin web")
	})
	t.Run("vault", func(t *testing.T) {
		text := onboardingHelp(t, "vault")
		require.Contains(t, text, "Only YubiKey accounts")
		for _, step := range []string{"create /shop/dev/API_KEY", "list /shop/dev", "lock"} {
			require.Contains(t, text, "ikc vault "+step)
		}
	})
}

func TestIkcSignupWithoutCards(t *testing.T) {
	m := libclient.NewMetaContextMain()
	defer m.Shutdown()
	s := newSignupState()
	require.NoError(t, s.selectYubiDevice(m, nil))
	s.requireYubiKey = true
	require.ErrorContains(t, s.selectYubiDevice(m, nil), "requires a YubiKey")
}

type canceledPIN struct{}

func (canceledPIN) GetPIN(libclient.MetaContext) (*proto.YubiPIN, error) { return nil, nil }

func TestIkcCanceledPIN(t *testing.T) {
	m := libclient.NewMetaContextMain()
	defer m.Shutdown()
	m.G().SetUIs(libclient.UIs{PIN: canceledPIN{}})
	pin, err := (&yubiPinFlags{promptPin: true}).getPIN(m)
	require.ErrorIs(t, err, core.CanceledInputError{})
	require.Nil(t, pin)
}

func TestIkcAccessHelp(t *testing.T) {
	t.Run("unlock PIN", func(t *testing.T) {
		m := libclient.NewMetaContextMain()
		defer m.Shutdown()
		require.Contains(t, onboardingHelp(t, "yubikey", "unlock"), "--prompt-pin")
		flags := yubiPinFlags{pin: "test-marker", promptPin: true}
		_, err := flags.getPIN(m)
		require.ErrorContains(t, err, "--prompt-pin")
		require.NotContains(t, err.Error(), flags.pin)
	})
	t.Run("spare", func(t *testing.T) {
		help := onboardingHelp(t, "yubikey", "add-spare")
		for _, text := range []string{"--check", "--serial", "--slot", "--pq-slot", "--name", "permanent", "full owner access", "no touch"} {
			require.Contains(t, help, text)
		}
		require.NotContains(t, help, "--pin ")
		require.NotContains(t, help, "--role ")
		legacy := onboardingHelp(t, "yubikey", "new")
		require.Contains(t, legacy, "reuse existing keys")
		require.Contains(t, legacy, "yubikey add-spare")
	})
	t.Run("previous agent", func(t *testing.T) {
		err := rpc.NewMethodV2NotFoundError(lcl.YubiProtocolID, 17, "Yubi")
		message := libclient.ErrToStringCLI(err)
		require.Contains(t, message, "agent")
		require.Contains(t, message, "same version")
		require.Contains(t, message, "backup")
		other := rpc.NewMethodV2NotFoundError(lcl.KeyProtocolID, 17, "Key")
		require.Equal(t, other.Error(), libclient.ErrToStringCLI(other))
	})
	t.Run("pending invitations", func(t *testing.T) {
		require.Contains(t, onboardingHelp(t, "team", "inbox"), "ikc team admit")
	})
	for _, path := range []string{
		"key device provision", "key assist", "key use-backup", "key use-yubikey",
		"backup use", "yubikey use", "yubikey unlock", "yubikey add-spare", "team", "team add", "team admit", "team change-roles",
	} {
		t.Run(path, func(t *testing.T) {
			text := onboardingHelp(t, strings.Fields(path)...)
			require.Contains(t, text, "ikc "+path)
			require.NotContains(t, text, "foks ")
		})
	}
}

func TestIkcYubiAndSocketFlags(t *testing.T) {
	t.Run("agent backup flag conflicts", func(t *testing.T) {
		m := libclient.NewMetaContextMain()
		defer m.Shutdown()
		c := agentCmd(m)
		err := RunAgent(m, c, &AgentCmdConfig{yubiManagementBackup: true, noYubiManagementBackup: true}, nil)
		require.ErrorContains(t, err, "cannot combine --yubikey-management-backup with --no-yubikey-management-backup")
	})

	t.Run("signup PIN flag validation", func(t *testing.T) {
		m := libclient.NewMetaContextMain()
		defer m.Shutdown()
		c := signupCmd(m)
		require.ErrorContains(t, RunSignup(m, c, &SignupCmdConfig{noPIN: true}, nil), "--no-pin requires --require-yubikey")
		require.ErrorContains(t, RunSignup(m, c, &SignupCmdConfig{requireYubiKey: true, promptPIN: true, noPIN: true}, nil), "cannot combine --prompt-pin with --no-pin")
	})

	t.Run("yubikey new defaults and conflicts", func(t *testing.T) {
		help := onboardingHelp(t, "yubikey", "new")
		require.Contains(t, help, "--no-pin")
		require.Contains(t, help, "--lock-with-pin")
		m := libclient.NewMetaContextMain()
		defer m.Shutdown()
		c := yubiNewCmd(m)
		f := c.Flags().Lookup("lock-with-pin")
		require.NotNil(t, f)
		require.Equal(t, "true", f.DefValue)
	})

	t.Run("AgentCmd.bind creates 0700 parent dir and preserves existing dir", func(t *testing.T) {
		oldMask := syscall.Umask(0o022)
		t.Cleanup(func() { syscall.Umask(oldMask) })

		newSock := filepath.Join(t.TempDir(), "new-runtime", "agent.sock")
		m1 := libclient.NewMetaContextMain()
		defer m1.Shutdown()
		root1 := rootCmdSwissArmyKnife()
		require.NoError(t, m1.Setup(root1))
		require.NoError(t, root1.ParseFlags([]string{"--home", filepath.Join(t.TempDir(), "h1"), "--socket", newSock, "--log-out", "stdout", "--log-err", "stderr"}))
		require.NoError(t, m1.Configure())
		var a1 AgentCmd
		require.NoError(t, a1.bind(m1))
		t.Cleanup(func() { _ = a1.sock.Close() })
		fi, err := os.Stat(filepath.Dir(newSock))
		require.NoError(t, err)
		require.Equal(t, os.FileMode(0o700), fi.Mode().Perm())

		existingDir := filepath.Join(t.TempDir(), "shared-runtime")
		require.NoError(t, os.MkdirAll(existingDir, 0o750))
		require.NoError(t, os.Chmod(existingDir, 0o750))
		existingSock := filepath.Join(existingDir, "agent.sock")
		m2 := libclient.NewMetaContextMain()
		defer m2.Shutdown()
		root2 := rootCmdSwissArmyKnife()
		require.NoError(t, m2.Setup(root2))
		require.NoError(t, root2.ParseFlags([]string{"--home", filepath.Join(t.TempDir(), "h2"), "--socket", existingSock, "--log-out", "stdout", "--log-err", "stderr"}))
		require.NoError(t, m2.Configure())
		var a2 AgentCmd
		require.NoError(t, a2.bind(m2))
		t.Cleanup(func() { _ = a2.sock.Close() })
		fi2, err := os.Stat(existingDir)
		require.NoError(t, err)
		require.Equal(t, os.FileMode(0o750), fi2.Mode().Perm())
	})
}
