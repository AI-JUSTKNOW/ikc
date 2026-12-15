package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/foks-proj/go-foks/client/libyubi"
	"github.com/stretchr/testify/require"
)

func TestIkcRejectsInvalidProfile(t *testing.T) {
	t.Setenv("USE_REAL_YUBIKEY", "0")
	dir := t.TempDir()
	file := filepath.Join(dir, "client.json")
	seed, err := libyubi.NewMockYubiSeed()
	require.NoError(t, err)
	args := []string{"--testing", "--mock-yubi-seed", seed.String(), "--home", dir, "agent", "--profile", file}
	const marker = "private-value-not-for-errors"
	const valid = `{"hosts":{"probe":"localhost:4430"},"probe_root_CAs":["-"]}`
	for name, data := range map[string]string{
		"missing":             "",
		"jsonnet":             "local x = 0; " + valid,
		"trailing":            valid + "{}",
		"other configuration": strings.Replace(valid, "{", `{"secrets-file":"`+marker+`",`, 1),
		"duplicate":           strings.Replace(valid, `"probe":`, `"probe":"`+marker+`","probe":`, 1),
		"no CA":               strings.Replace(valid, `["-"]`, "[]", 1),
		"file as CA":          strings.Replace(valid, `"-"`, `"/tmp/`+marker+`"`, 1),
		"mixed trust":         strings.Replace(valid, `["-"]`, `["-", "-"]`, 1),
		"not a certificate":   strings.Replace(valid, `"-"`, `"-----BEGIN CERTIFICATE-----\nYQ==\n-----END CERTIFICATE-----\n"`, 1),
		"host":                strings.Replace(valid, "localhost", "-bad.host", 1),
		"port":                strings.Replace(valid, "4430", "65535", 1),
		"large":               valid + strings.Repeat(" ", 1<<20),
	} {
		t.Run(name, func(t *testing.T) {
			if data != "" {
				require.NoError(t, os.WriteFile(file, []byte(data), 0600))
				defer os.Remove(file)
			}
			err := MainInner(args, nil)
			require.ErrorContains(t, err, "client profile")
			if name == "not a certificate" {
				require.ErrorContains(t, err, "invalid discovery root")
			}
			require.NotContains(t, err.Error(), marker)
		})
	}
	// No CLI or environment override can change the trust roots, routing or
	// configuration while a public server profile is in use.
	for _, flag := range []string{"--standalone", "--daemon", "--hosts-probe=other", "--hosts-beacon=other", "--probe-root-cas=-", "--config=other", "--dns-aliases=test=other"} {
		require.ErrorContains(t, MainInner(append(args, flag), nil), "cannot combine --profile")
	}
	for _, name := range []string{"FOKS_CONFIG", "FOKS_HOSTS_PROBE", "FOKS_HOSTS_BEACON", "FOKS_PROBE_ROOT_CAS", "FOKS_DNS_ALIASES"} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(name, marker)
			err := MainInner(args, nil)
			require.ErrorContains(t, err, name)
			require.NotContains(t, err.Error(), marker)
		})
	}
	files, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Empty(t, files)
}
