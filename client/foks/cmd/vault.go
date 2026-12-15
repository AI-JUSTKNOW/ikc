package cmd

import (
	"fmt"
	"io"
	"os"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/foks-proj/go-foks/client/agent"
	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/client/libvault"
	"github.com/foks-proj/go-foks/lib/vault"
	"github.com/foks-proj/go-foks/proto/lcl"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/spf13/cobra"
)

func vaultPartyID(s string) (proto.PartyID, error) {
	id, err := proto.ImportEntityIDFromString(s)
	if err != nil {
		return nil, ArgsError("expected a local user or team ID")
	}
	return id.ToPartyID()
}

// Values never appear in command arguments. Refuse interactive input,
// which could echo a secret to the terminal before the agent receives it.
func readVaultInput(input io.Reader, filename string) (proto.VaultPlaintext, error) {
	if filename != "" && filename != "-" {
		file, err := os.Open(filename)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		input = file
	}
	if f, ok := input.(*os.File); ok && (FileStream{File: f}).IsATTY() {
		return nil, ArgsError("pipe the value on standard input or use --file")
	}
	raw, err := io.ReadAll(io.LimitReader(input, vault.MaxSnapshotBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > vault.MaxSnapshotBytes {
		return nil, ArgsError("the value exceeds the vault size limit")
	}
	return raw, nil
}

type vaultGrantActions struct {
	List, Read, Create, Update, Delete, Manage bool
}

func grantActions(rule proto.VaultRule) vaultGrantActions {
	return vaultGrantActions{List: rule.List, Read: !rule.ListOnly, Update: rule.Update}
}

func vaultDigest(s string, source string) (proto.StdHash, error) {
	var token proto.StdHash
	raw, err := proto.B62Decode(s)
	if err != nil || token.ImportFromBytes(raw) != nil || token.IsZero() || token.String() != s {
		return proto.StdHash{}, ArgsError("use the exact token from " + source)
	}
	return token, nil
}

func printVaultRule(term libclient.TerminalUIer, rule proto.VaultRule) error {
	uid, err := rule.Recipient.Uid.StringErr()
	if err != nil {
		return err
	}
	expiry := "never"
	if rule.Expires != 0 {
		expiry = rule.Expires.Import().UTC().Format(time.RFC3339)
	}
	a := grantActions(rule)
	// Escape non-ASCII runes so that two different paths never look alike.
	term.Printf("%s\t%+q\tfolder=%t list=%t read=%t create=%t update=%t delete=%t manage=%t expires=%s\n",
		uid, rule.Path, rule.Folder, a.List, a.Read, a.Create, a.Update, a.Delete, a.Manage, expiry)
	return nil
}

func printVaultPreview(m libclient.MetaContext, workspace proto.PartyID, p lcl.VaultGrantPreview) error {
	id, err := workspace.StringErr()
	if err != nil {
		return err
	}
	if m.G().Cfg().JSONOutput() {
		return JSONOutput(m, struct {
			lcl.VaultGrantPreview
			Workspace         string
			Actions           vaultGrantActions
			FutureDescendants bool
		}{p, id, grantActions(p.Rule), p.Rule.Folder})
	}
	term := m.G().UIs().Terminal
	term.Printf("Workspace: %s\n", id)
	if err := printVaultRule(term, p.Rule); err != nil {
		return err
	}
	term.Printf("Matching secrets: %d\n", len(p.Paths))
	for _, path := range p.Paths {
		term.Printf("  %+q\n", path)
	}
	if p.Rule.Folder {
		term.Printf("Future descendants will inherit this grant.\n")
	}
	term.Printf("No changes saved. To confirm, repeat the grant without --dry-run and add --if-preview %s\n", p.Token.String())
	return nil
}

func vaultCmd(m libclient.MetaContext) *cobra.Command {
	top := &cobra.Command{
		Use:   "vault",
		Short: "Manage encrypted secrets and path grants (experimental)",
		Long: "Use absolute paths without a trailing slash. A grant applies to one user on this host.\n" +
			"Use separate accounts and agent sockets for restricted processes. Use test data during development.\n" +
			"All paths use the same grant rules, including production paths.",
		Example: fmt.Sprintf(`  # Only YubiKey accounts use vault unlock and vault lock.
  %[1]s vault unlock
  printf 'demo' | %[1]s vault create /shop/dev/API_KEY
  %[1]s vault list /shop/dev
  %[1]s vault lock`, libclient.CLIName()),
		SilenceUsage: true,
		RunE:         subcommandHelp,
	}
	var workspace string
	top.PersistentFlags().StringVar(&workspace, "workspace", "", "user or team ID on this host (default is your own vault)")
	type handler func(*cobra.Command, []string, lcl.VaultClient, lcl.VaultTarget) error
	add := func(use, short string, count int, fn handler) *cobra.Command {
		cmd := &cobra.Command{
			Use: use, Short: short, Args: cobra.ExactArgs(count), SilenceUsage: true,
			RunE: func(cmd *cobra.Command, args []string) error {
				opts := agent.StartupOpts{NeedUser: true, NeedUnlockedUser: true}
				return quickStartLambda(m, &opts, func(cli lcl.VaultClient) error {
					actor, err := cli.ClientVaultIdentity(m.Ctx())
					if err != nil {
						return err
					}
					target := lcl.VaultTarget{Actor: actor, Workspace: actor.Uid.ToPartyID()}
					if cmd.Flags().Changed("workspace") {
						if cmd.Name() == "id" || cmd.Name() == "share-identity" || cmd.Name() == "lock" {
							return ArgsError("this command applies to your account only")
						}
						target.Workspace, err = vaultPartyID(workspace)
						if err != nil {
							return err
						}
					}
					return fn(cmd, args, cli, target)
				})
			},
		}
		top.AddCommand(cmd)
		return cmd
	}

	add("id", "Print your user ID", 0, func(_ *cobra.Command, _ []string, _ lcl.VaultClient, target lcl.VaultTarget) error {
		id, err := target.Actor.Uid.StringErr()
		if err != nil {
			return err
		}
		m.G().UIs().Terminal.Printf("%s\n", id)
		return nil
	})
	add("unlock", "Use your daily YubiKey for a five-minute session with one workspace", 0,
		func(_ *cobra.Command, _ []string, cli lcl.VaultClient, target lcl.VaultTarget) error {
			expiry, err := cli.ClientVaultUnlock(m.Ctx(), target)
			if err != nil {
				return err
			}
			m.G().UIs().Terminal.Printf("Vault session expires at %s.\n",
				expiry.Import().UTC().Format(time.RFC3339))
			return nil
		})
	add("lock", "End the current YubiKey vault session", 0,
		func(_ *cobra.Command, _ []string, cli lcl.VaultClient, target lcl.VaultTarget) error {
			return cli.ClientVaultLock(m.Ctx(), target.Actor)
		})
	view := add("share-identity <viewer-id>", "Allow a local user or team to view your FOKS identity", 1,
		func(_ *cobra.Command, args []string, cli lcl.VaultClient, target lcl.VaultTarget) error {
			viewer, err := vaultPartyID(args[0])
			if err != nil {
				return err
			}
			return cli.ClientVaultView(m.Ctx(), lcl.ClientVaultViewArg{Actor: target.Actor, Viewer: viewer})
		})
	view.Long = "On a private host, this gives the viewer persistent access to your FOKS identity and public keys.\n" +
		"Secret grants are separate. Revoking a secret grant leaves this permission in place."

	for _, op := range []struct{ name, help string }{
		{"create", "Create a secret from standard input (owner only)"},
		{"update", "Replace an existing value from standard input"},
	} {
		var file string
		cmd := add(op.name+" <path>", op.help, 1,
			func(cmd *cobra.Command, args []string, cli lcl.VaultClient, target lcl.VaultTarget) error {
				path := makeKVPath(args[0])
				if op.name == "create" {
					if err := libvault.CheckNewPath(path); err != nil {
						return err
					}
				}
				data, err := readVaultInput(cmd.InOrStdin(), file)
				if err != nil {
					return err
				}
				return cli.ClientVaultWrite(m.Ctx(), lcl.ClientVaultWriteArg{
					Target: target, Path: path, Value: data, Create: op.name == "create",
				})
			})
		cmd.Flags().StringVarP(&file, "file", "f", "", "read the exact bytes of this file")
	}
	var exportCheckpoint bool
	cp := add("checkpoint <path>", "Print a verified value checkpoint for a second device", 1,
		func(_ *cobra.Command, args []string, cli lcl.VaultClient, target lcl.VaultTarget) error {
			var hash proto.StdHash
			var err error
			if exportCheckpoint {
				hash, err = cli.ClientVaultExportCheckpoint(m.Ctx(), lcl.ClientVaultExportCheckpointArg{Target: target, Folder: makeKVPath(args[0])})
			} else {
				hash, err = cli.ClientVaultCheckpoint(m.Ctx(), lcl.ClientVaultCheckpointArg{Target: target, Path: makeKVPath(args[0])})
			}
			if err != nil {
				return err
			}
			m.G().UIs().Terminal.Printf("%s\n", hash.String())
			return nil
		})
	cp.Long = "Print the checkpoint of one value for vault get --if-checkpoint.\n" +
		"With --export, the argument is a folder. Print the checkpoint of the secrets in that folder\n" +
		"that you can list and read, for vault export --if-checkpoint. Values are not printed."
	cp.Flags().BoolVar(&exportCheckpoint, "export", false, "print the checkpoint of vault export for this folder")
	var show bool
	var checkpoint string
	get := add("get <path>", "Write a secret to standard output", 1,
		func(cmd *cobra.Command, args []string, cli lcl.VaultClient, target lcl.VaultTarget) error {
			term := m.G().UIs().Terminal
			if term.IsOutputTTY() && !show {
				return ArgsError("redirect standard output or use --show to display the secret")
			}
			path := makeKVPath(args[0])
			var data proto.VaultPlaintext
			var err error
			if cmd.Flags().Changed("if-checkpoint") {
				hash, parseErr := vaultDigest(checkpoint, "vault checkpoint")
				if parseErr != nil {
					return parseErr
				}
				data, err = cli.ClientVaultGetAt(m.Ctx(), lcl.ClientVaultGetAtArg{Target: target, Path: path, Checkpoint: hash})
			} else {
				data, err = cli.ClientVaultGet(m.Ctx(), lcl.ClientVaultGetArg{Target: target, Path: path})
			}
			if err != nil {
				return err
			}
			if term.IsOutputTTY() {
				if !utf8.Valid(data) {
					return ArgsError("redirect binary output to a file or pipe")
				}
				for _, r := range string(data) {
					if unicode.IsControl(r) && r != '\n' && r != '\t' {
						return ArgsError("redirect binary output to a file or pipe")
					}
				}
			}
			_, err = term.OutputStream().Write(data)
			return err
		})
	get.Flags().BoolVar(&show, "show", false, "allow text output on the terminal")
	get.Flags().StringVar(&checkpoint, "if-checkpoint", "", "require the exact checkpoint from a trusted device")

	var destination, exportExpected string
	export := add("export <folder>", "Save the secrets you can list and read to a new JSON file", 1,
		func(cmd *cobra.Command, args []string, cli lcl.VaultClient, target lcl.VaultTarget) error {
			var expected *proto.StdHash
			if cmd.Flags().Changed("if-checkpoint") {
				hash, err := vaultDigest(exportExpected, "vault checkpoint --export")
				if err != nil {
					return err
				}
				expected = &hash
			}
			return exportVault(m.Ctx(), cli, target, makeKVPath(args[0]), expected, destination)
		})
	export.Long = "Export the descendants you can both list and read. Use / for the whole workspace.\n" +
		"The JSON file contains plaintext names and Base64 values. Base64 does not encrypt the values.\n" +
		"Choose a new file in a private directory on encrypted storage. The command never overwrites a file.\n" +
		"A job that starts without its client home has no local checkpoints. Give it --if-checkpoint\n" +
		"with the output of vault checkpoint --export from a trusted device."
	export.Flags().StringVar(&destination, "out", "", "new file for the unencrypted export (required)")
	export.Flags().StringVar(&exportExpected, "if-checkpoint", "", "require the exact export checkpoint from a trusted device")

	add("list <folder>", "List accessible descendants with list permission", 1,
		func(_ *cobra.Command, args []string, cli lcl.VaultClient, target lcl.VaultTarget) error {
			paths, err := cli.ClientVaultList(m.Ctx(), lcl.ClientVaultListArg{Target: target, Folder: makeKVPath(args[0])})
			if err != nil {
				return err
			}
			if m.G().Cfg().JSONOutput() {
				return JSONOutput(m, paths)
			}
			for _, path := range paths {
				m.G().UIs().Terminal.Printf("%s\n", libvault.DisplayPath(path))
			}
			return nil
		})
	add("delete <path>", "Delete a secret and its exact grants (owner only)", 1,
		func(_ *cobra.Command, args []string, cli lcl.VaultClient, target lcl.VaultTarget) error {
			return cli.ClientVaultRemove(m.Ctx(), lcl.ClientVaultRemoveArg{Target: target, Path: makeKVPath(args[0])})
		})

	var folder, list, listOnly, update, dryRun bool
	var expires, preview string
	grant := add("grant <path> <user-id>", "Grant access to a local user (owner only)", 2,
		func(cmd *cobra.Command, args []string, cli lcl.VaultClient, target lcl.VaultTarget) error {
			uid, err := vaultRecipient(args[1])
			if err != nil {
				return err
			}
			rule := proto.VaultRule{
				Recipient: proto.FQUser{Uid: uid, HostID: target.Actor.HostID}, Path: makeKVPath(args[0]),
				Folder: folder, List: list || listOnly, ListOnly: listOnly, Update: update,
			}
			if err := libvault.CheckNewPath(rule.Path); err != nil {
				return err
			}
			if cmd.Flags().Changed("expires") {
				when, err := time.Parse(time.RFC3339, expires)
				if err != nil || !when.After(m.G().Now()) {
					return ArgsError("use a future RFC 3339 timestamp with a time zone")
				}
				rule.Expires = proto.ExportTime(when)
			}
			if !cmd.Flags().Changed("if-preview") {
				p, err := cli.ClientVaultPreview(m.Ctx(), lcl.ClientVaultPreviewArg{Target: target, Rule: rule})
				if err != nil {
					return err
				}
				if err := printVaultPreview(m, target.Workspace, p); err != nil {
					return err
				}
				if !dryRun {
					return ArgsError("owner confirmation required, repeat the grant with --if-preview")
				}
				return nil
			}
			token, err := vaultDigest(preview, "--dry-run")
			if err != nil {
				return err
			}
			return cli.ClientVaultApply(m.Ctx(), lcl.ClientVaultApplyArg{Target: target, Rule: rule, Expected: &token})
		})
	grant.Long = "Grant read access to one secret by default. Use --list-only to share names without values.\n" +
		"Review the workspace, recipient, permissions and matching paths with --dry-run.\n" +
		"Replace --dry-run with --if-preview <token> to confirm. Without confirmation nothing is saved."
	grant.Flags().BoolVar(&folder, "folder", false, "include current and future descendants")
	grant.Flags().BoolVar(&list, "list", false, "include this secret in listings")
	grant.Flags().BoolVar(&listOnly, "list-only", false, "allow listing without reading values")
	grant.Flags().BoolVar(&update, "update", false, "allow changes to existing values")
	grant.Flags().StringVar(&expires, "expires", "", "grant expiry in RFC 3339 format")
	grant.Flags().BoolVar(&dryRun, "dry-run", false, "preview permissions without saving")
	grant.Flags().StringVar(&preview, "if-preview", "", "confirm this grant with the matching preview token")
	grant.MarkFlagsMutuallyExclusive("list-only", "update")
	grant.MarkFlagsMutuallyExclusive("dry-run", "if-preview")
	add("revoke <path> <user-id>", "Remove a grant and rotate the keys (owner only)", 2,
		func(_ *cobra.Command, args []string, cli lcl.VaultClient, target lcl.VaultTarget) error {
			uid, err := vaultRecipient(args[1])
			if err != nil {
				return err
			}
			return cli.ClientVaultRevoke(m.Ctx(), lcl.ClientVaultRevokeArg{
				Target: target, Path: makeKVPath(args[0]), Recipient: uid,
			})
		})
	add("grants", "List the workspace rules (owner only)", 0,
		func(_ *cobra.Command, _ []string, cli lcl.VaultClient, target lcl.VaultTarget) error {
			rules, err := cli.ClientVaultInspect(m.Ctx(), target)
			if err != nil {
				return err
			}
			if m.G().Cfg().JSONOutput() {
				return JSONOutput(m, rules)
			}
			for _, rule := range rules {
				if err := printVaultRule(m.G().UIs().Terminal, rule); err != nil {
					return err
				}
			}
			return nil
		})
	rekey := add("rekey", "Rotate keys (owner only). An owner key change removes all grants on rekey", 0,
		func(_ *cobra.Command, _ []string, cli lcl.VaultClient, target lcl.VaultTarget) error {
			return cli.ClientVaultRekey(m.Ctx(), target)
		})
	rekey.Long = "Rotate all value keys in this vault (owner only).\n" +
		"If the owner key generation changed, rekey keeps the values and removes all grants.\n" +
		"Preview and confirm each grant you want to restore.\n" +
		"If the generation stayed the same, rekey removes only expired grants and grants tied to previous team memberships."
	return top
}

func vaultRecipient(s string) (proto.UID, error) {
	id, err := vaultPartyID(s)
	if err != nil || !id.IsUser() {
		return proto.UID{}, ArgsError("expected a local user ID")
	}
	return id.UID()
}

func init() { AddCmd(vaultCmd) }
