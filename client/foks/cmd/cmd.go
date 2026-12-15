// Copyright (c) 2025 ne43, Inc.
// Licensed under the MIT License. See LICENSE in the project root for details.

package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/lib/core"
	"github.com/spf13/cobra"
)

func rootCmdSwissArmyKnife() *cobra.Command {
	name := libclient.CLIName()
	// Release tags can include a prerelease suffix. Keep the numeric version
	// used for protocol negotiation independent of the CLI display version.
	version := core.CurrentSoftwareVersion.String()
	if tag, ok := strings.CutPrefix(libclient.LinkerVersion, "v"); ok && tag != "" {
		version = tag
	}
	root := &cobra.Command{
		Use:   name,
		Short: "ikc client for encrypted personal and team secrets",
		Long: `ikc manages end-to-end encrypted secrets on your own server.
Use synthetic data during the free beta. Legacy KV files have separate permissions.`,
		Example: fmt.Sprintf(`  # Print the software account guide without connecting to a server.
  %[1]s quickstart

  # For YubiKey signup, verify client.json with the operator.
  %[1]s agent --profile ./client.json

  # Leave the agent running. Signup writes two keys to a test YubiKey.
  # In a second terminal, use a key with a PIV PIN and two empty slots.
  %[1]s signup --require-yubikey --prompt-pin
  %[1]s vault unlock
  %[1]s vault --help`, name),
		Version: version,
	}
	root.AddGroup(
		&cobra.Group{ID: "start", Title: "Getting started:"},
		&cobra.Group{ID: "access", Title: "Keys and access:"},
	)
	return root
}

type CommandBuilder func(m libclient.MetaContext) *cobra.Command

type Commands struct {
	cmds []CommandBuilder
}

func (c *Commands) push(f func(m libclient.MetaContext) *cobra.Command) {
	c.cmds = append(c.cmds, f)
}

func (c *Commands) init(m libclient.MetaContext, root *cobra.Command) {
	for _, cmd := range c.cmds {
		child := cmd(m)
		switch child.Name() {
		case "agent", "quickstart", "signup", "status", "vault":
			child.GroupID = "start"
		case "backup", "key", "passphrase", "team", "yubikey":
			child.GroupID = "access"
		case "admin", "logsend", "rt":
			// The self-hosted pilot has no web, log upload or chat service.
			child.Hidden = root.Name() == "ikc"
		}
		root.AddCommand(child)
	}
}

func quickstartCmd(_ libclient.MetaContext) *cobra.Command {
	return &cobra.Command{
		Use:   "quickstart",
		Short: "Print an offline guide to your first vault with a software key",
		Args:  cobra.ExactArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintf(cmd.OutOrStdout(), `ikc free beta · Use synthetic data only.

For a new software account, get client.json and the five expected service
addresses from your operator. Get your private invitation separately.
Verify the file through a trusted channel before you use it.

Prefer a YubiKey? Read %[1]s signup --help before you create an account.
Enrollment writes two keys to the device. Use a dedicated test YubiKey.

1. Start the agent in the directory that contains client.json.

   %[1]s agent --profile ./client.json

   Check the five service addresses with your operator. Stop on any mismatch.
   Leave this terminal open.

2. Open a second terminal under the same login. Create the account once.

   %[1]s --simple-ui signup

   Choose local device keys if asked. Check the server address.
   Use a test email address. Enter the invitation only at the hidden prompt.

3. On Linux, set a passphrase immediately after signup. Enter it at the
   prompts. Skip this step if the account already has a passphrase.

   %[1]s passphrase set

4. As the owner, create the synthetic sample. Stop if creation fails.
   Check that the list shows API_KEY.

   printf 'demo' | %[1]s vault create /shop/dev/API_KEY
   %[1]s vault list /shop/dev

   In Bash or Zsh, verify the first read of this sample only.
   Stop unless you see "Sample verified".

   (
     set -o pipefail
     %[1]s vault get /shop/dev/API_KEY | cmp -s - <(printf demo) &&
       echo 'Sample verified'
   )

5. For a planned restart, stop the agent from the second terminal.

   %[1]s ctl shutdown

   Wait for the agent to exit. In the first terminal, use the same profile.

   %[1]s agent --profile ./client.json

   If you set a passphrase, unlock the account in the second terminal.

   %[1]s passphrase unlock
`, cmd.Root().Name())
			return err
		},
	}
}

func versionCmd(m libclient.MetaContext) *cobra.Command {
	var verbose bool
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print the client version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("%s version %s\n", cmd.Root().Name(), cmd.Root().Version)
			if verbose {
				fmt.Printf(" - commit: %s\n", libclient.LinkerVersion)
				fmt.Printf(" - protocol compatibility version: %d\n", core.CurrentCompatibilityVersion)
				if libclient.LinkerPackaging != "" {
					fmt.Printf(" - packaging: %s\n", libclient.LinkerPackaging)
				}
			}
		},
	}
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "show more version information")
	return cmd
}

func AddCmd(b CommandBuilder) {
	cmds.push(b)
}

var cmds Commands

func Main() {
	err := MainInner(nil, nil)
	rc := 0
	if err != nil {
		rc = -1
	}
	os.Exit(rc)
}

func MainInner(args []string, testSetupHook func(m libclient.MetaContext) error) error {
	core.DebugStop()

	m := libclient.NewMetaContextMain()
	defer m.Shutdown()

	root := rootCmdSwissArmyKnife()
	cmds.init(m, root)
	if args != nil {
		root.SetArgs(args)
	}
	err := m.Setup(root)
	if err != nil {
		return err
	}
	SetUIs(m)

	// Tests might want to substitue a mocked out UI for simulating user input/output.
	// That can happen here.
	if testSetupHook != nil {
		err = testSetupHook(m)
		if err != nil {
			return err
		}
	}
	ConfigureHelp(m, root)

	err = root.ExecuteContext(m.Ctx())
	if err != nil {
		s := libclient.ErrToStringCLI(err)
		fmt.Fprintf(os.Stderr, "Error: %s\n", s)
		return err
	}

	return nil
}

func init() {
	AddCmd(quickstartCmd)
	AddCmd(versionCmd)
}
