package simple_ui

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/lib/core"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/stretchr/testify/require"
)

// Run the public signup methods with a separate input stream for each field.
// These tests use the process terminal streams and must run sequentially.
func signupInput(t *testing.T, input string) func() string {
	t.Helper()
	in, writer, err := os.Pipe()
	require.NoError(t, err)
	_, err = io.WriteString(writer, input)
	require.NoError(t, writer.Close())
	require.NoError(t, err)
	out, err := os.CreateTemp(t.TempDir(), "screen")
	require.NoError(t, err)
	prevIn, prevOut := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = in, out
	t.Cleanup(func() {
		os.Stdin, os.Stdout = prevIn, prevOut
		require.NoError(t, in.Close())
		require.NoError(t, out.Close())
	})
	return func() string {
		screen, err := os.ReadFile(out.Name())
		require.NoError(t, err)
		return string(screen)
	}
}

func TestIkcSignupFields(t *testing.T) {
	m := libclient.NewMetaContextMain()
	defer m.Shutdown()
	ui := &SignupUI{}
	t.Run("email", func(t *testing.T) {
		signupInput(t, "invalid\rpilot@example.com\r")
		email, err := ui.GetEmail(m)
		require.NoError(t, err)
		require.Equal(t, "pilot@example.com", string(*email))
	})
	t.Run("username", func(t *testing.T) {
		signupInput(t, "x\rpilotuser\r")
		name, err := ui.GetUsername(m)
		require.NoError(t, err)
		require.Equal(t, "pilotuser", string(*name))
	})
	t.Run("device", func(t *testing.T) {
		signupInput(t, "\rwork  laptop\r")
		device, err := ui.GetDeviceName(m)
		require.NoError(t, err)
		require.Equal(t, "work laptop", string(*device))
	})
	t.Run("server", func(t *testing.T) {
		signupInput(t, "x\rlocalhost:4430\r")
		server, err := ui.PickServer(m, "", 0)
		require.NoError(t, err)
		require.Equal(t, "localhost:4430", string(*server))
	})
	t.Run("cancel", func(t *testing.T) {
		signupInput(t, "\x03")
		email, err := ui.GetEmail(m)
		require.Nil(t, email)
		require.ErrorIs(t, err, io.EOF)
	})
}

func TestIkcHiddenPhrases(t *testing.T) {
	m := libclient.NewMetaContextMain()
	defer m.Shutdown()
	const invalid = "invalid-phrase-marker"
	checkScreen := func(t *testing.T, out, phrase string) {
		t.Helper()
		require.True(t, strings.Contains(out, "Try again"))
		require.False(t, strings.Contains(out, invalid))
		require.False(t, strings.Contains(out, strings.Join(strings.Fields(phrase)[:3], " ")))
	}
	t.Run("backup", func(t *testing.T) {
		key, err := core.NewBackupKey()
		require.NoError(t, err)
		words, err := key.Export()
		require.NoError(t, err)
		want := words.Flatten().String()
		screen := signupInput(t, invalid+"\r"+want+"\r")
		got, err := new(BackupUI).GetBackupKeyHESP(m)
		require.NoError(t, err)
		require.True(t, got.Flatten().String() == want)
		checkScreen(t, screen(), want)
	})
	t.Run("device pairing", func(t *testing.T) {
		phrase := core.NewHESP(core.KexSeedHESPConfig)
		require.NoError(t, phrase.Generate())
		want := phrase.ToString()
		screen := signupInput(t, invalid+"\r"+want+"\r")
		got, err := new(SignupUI).GetKexHESP(m, proto.NewKexHESP("example"), nil)
		require.NoError(t, err)
		require.True(t, got.String() == want)
		checkScreen(t, screen(), want)
	})
}

func TestIkcPINRequiresTerminal(t *testing.T) {
	m := libclient.NewMetaContextMain()
	defer m.Shutdown()
	screen := signupInput(t, "654321\r")
	pin, err := new(PINUI).GetPIN(m)
	require.ErrorContains(t, err, "requires a terminal")
	require.Nil(t, pin)
	require.Empty(t, screen())
}
