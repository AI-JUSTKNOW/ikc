# ikc (It Keeps Credentials) client · Private beta

Use ikc to give a developer or job access to a specific secret or folder.
The free beta from AI JUSTKNOW, LLC uses macOS and Linux clients with a self-hosted Linux server.
Each client uses FOKS identities and a local agent.
Use synthetic data only. The beta has had an AI review. It still lacks an independent human audit.

## Start here

Use a client that your operator has verified. The private beta has no public signed download.
If you have the client source, follow the [build instructions](#build-and-inspect-the-client).

For a new software account, print the offline guide.

```sh
ikc quickstart
```

This command prints instructions. It creates no account or files and needs no agent or network.
Get `client.json` and the five expected service addresses from your operator. Get your private invitation separately.
Verify the profile through a trusted channel. Use local device keys if the client offers a choice.
Enter the invitation only at the hidden prompt. Use a test email address.
On Linux, run `ikc passphrase set` immediately after initial software signup. Enter the passphrase only at the prompts.
If the account already has a passphrase, keep it. Never repeat signup to restart or recover an account.

As the owner, follow the guide to create the synthetic sample. Check the first read in Bash or Zsh with `cmp`.
Stop unless you see “Sample verified”. The check compares the sample with `demo` without displaying the value.
Machine accounts cannot create a sample.

For a hardware account, follow [Open your first vault](#open-your-first-vault) instead.
Enrollment writes two keys to the device. Use a dedicated test YubiKey.
Software accounts and recovery phrases are allowed. For human users, we recommend two YubiKeys.
Register the spare before you lose the primary key. Keep the two keys in separate places.
The compatibility name `foks` uses the same accounts, agent socket and local files.
In a recovery test, a clean client on a second Mac used the registered spare after a server restart.
The first read matched the updated sample and its checkpoint. An earlier failure on one Mac remains unexplained.

## Verify a download before installation

Use these steps when a signed release becomes available on [GitHub Releases](https://github.com/AI-JUSTKNOW/ikc/releases).
On macOS and Linux, install Minisign 2 from a trusted package manager.
Obtain the published ikc release public key through an independent channel that your administrator has verified.
Save it as `ikc-release.pub` in your home directory.
Do not use a key supplied with the download.
If you cannot authenticate the key, stop.

Download the tar archive for your system and its matching `.tar.minisig` file into a new directory.
In that directory, replace `VERSION` and `ARCH` with the release number and architecture.
Use `darwin` for macOS or `linux` for Linux.

```sh
archive=ikc-vVERSION-darwin-ARCH.tar
minisign -V -p "$HOME/ikc-release.pub" -m "$archive" -x "$archive.minisig" &&
    tar -xf "$archive"
```

Stop if either command fails. On Linux, the archive contains `ikc`.
On macOS, extract the inner ZIP and check the executable before installation.

```sh
ditto -x -k ikc.zip . &&
    codesign --verify --strict --verbose=2 ./ikc &&
    spctl -a -vv --type execute ./ikc
```

Install `ikc` in a directory on your PATH only after all applicable checks succeed.

## Build and inspect the client

Use Go 1.26.12, a C compiler and PC/SC development files.
On macOS use the command line developer tools. On Debian install `gcc`, `pkg-config` and `libpcsclite-dev`.
Use a clean client source directory. The first command that downloads dependencies needs network access or a populated module cache.

```sh
export GOWORK=off GOTOOLCHAIN=local CGO_ENABLED=1 USE_REAL_YUBIKEY=0
go version
go mod download
go mod verify
go build -mod=readonly -trimpath -buildvcs=false -o ./build/ikc ./client/foks
./build/ikc vault --help
go version -m ./build/ikc
go test -mod=readonly -count=1 ./client/... ./lib/... ./proto/...
```

The tests use mock YubiKeys. Keep `USE_REAL_YUBIKEY=0`.
Run `go list -mod=readonly -deps ./client/foks` to inspect the packages in the executable.
Compare builds on the same operating system and processor with the same Go toolchain, C compiler and system libraries.
For a second build, use a new directory and Go build cache. Set `GOPROXY=off` after the first download.
Compare the unsigned files with `cmp`. Signing and packaging can change the bytes.

The [public schemas](proto-src) describe local agent messages, vault records and remote calls.
The client includes the [generated code](proto). To regenerate it in a disposable copy of the client source, run these commands from its root.

```sh
for pkg in lib lcl rem
do
    (cd "proto/$pkg" &&
        go tool github.com/foks-proj/go-snowpack-compiler/snowpc -l go -p "$pkg" \
          -I "../../proto-src/$pkg" -O . &&
        go fmt .) || exit 1
done
```

Compare the regenerated Go files with the original copy before you build.

## Open your first vault

The examples assume that `ikc` is on your PATH. You can also use the full path to the executable.
On Linux the agent needs access to the PC/SC service for a YubiKey.
Use a dedicated test YubiKey with firmware 5.3 or later.
Use an existing PIV PIN of 6 to 8 digits. The client rejects the factory PIN.
The pilot used a 24-byte management key protected by that PIN.
The client cannot use a stored 16-byte or 32-byte management key.

Enrollment writes two keys to the device. Before each write, the client verifies that the slot contains neither a key nor a certificate.
If a reader is busy, close the other application and list the devices again.
Stop if you cannot identify your test key.

1. Get `client.json` and a private invitation from your operator.
   Verify the file through a trusted channel. It selects the server and its certificate roots.
2. In the directory that contains the profile, start the agent.

   ```sh
   ikc agent --profile ./client.json
   ```

   Compare the five addresses with the operator's settings. Leave this terminal open.
   A certificate error or an unexpected service address stops startup.
   Encrypted server backup of the YubiKey PIV management key is **off by default** (`--no-yubikey-management-backup` is still accepted as a no-op for compatibility).
   Pass `--yubikey-management-backup` if you explicitly want this agent to upload the encrypted management key so another device on the account can unblock a PIN-locked card with `ikc yubikey recover`.
   Existing server backups remain readable without that flag.
   Spare YubiKey registration (`yubikey add-spare`) and account recovery (`yubikey use`, `backup use`) do not depend on server management key backup.
   Without server backup, record the 24-byte management key offline (or rely on a registered spare YubiKey or recovery phrase) if you ever need `ikc yubikey recover --management-key`.
3. In a second terminal under the same login, create the account once.

   ```sh
   ikc signup --require-yubikey
   ```

   Select the key and verify the server. Enter the invitation at the hidden prompt.
   Choose two empty slots. Record the serial number and the first slot privately for recovery.
   The second slot supplies the seed for the post-quantum key.
   Enter your current PIV PIN at the prompt. Never put the invitation or PIN on the command line.
   Both new keys require the PIN by default (`--prompt-pin` is accepted for compatibility). Neither requires a touch.
   `ikc yubikey new` also requires a PIN for newly generated keys by default.
   Both commands accept `--no-pin` to opt out with a warning (not recommended).
   The client leaves the PIN, PUK and management key unchanged.
   If enrollment stops, inspect the slots before you start again. A disconnection can leave the first key on the device.

   For a software key, follow [Start here](#start-here) instead.
4. Create a sample secret and list its name.
   Only YubiKey accounts use the first and last commands.
   With a software key, skip `vault unlock` and `vault lock`.

   ```sh
   ikc vault unlock
   printf '%s' demo | ikc vault create /shop/dev/API_KEY
   ikc vault list /shop/dev
   ikc vault lock
   ```

The agent caches your PIN. `vault lock` ends the vault session and leaves the account unlocked.
Run `ikc key lock` to lock the account and discard the active card's cached PIN and management key.

`vault unlock` verifies a signature. Keep the key connected for the first read.
The agent can use it again to decrypt your account keys.
If the card rejects the cached PIN, the agent discards that PIN and its cached management key.
Stop if you do not know the current PIN or the card reports no attempts left.
Do not guess. If you know the current PIN and have attempts left, follow the restart steps below.

For a planned restart, run `ikc ctl shutdown` in the second terminal. Wait for the foreground agent to exit.
If it does not exit, preserve the client home. Stop the exercise before starting another agent.
Start the agent again with the same profile (and `--yubikey-management-backup` only if you want server management key backup enabled).
For a YubiKey account, run `ikc yubikey unlock --prompt-pin` and then `ikc vault unlock`.
If a passphrase protects your software key, use `ikc passphrase unlock`.
The [manual page](client/foks/foks.1) describes the other vault operations.

The agent reads the profile at startup. It does not install a service or copy the profile.
Use the original server file. Keep local settings in your own configuration.
The existing `--config` option still resolves relative names in the client configuration directory.
Never use it to load a shared profile as executable Jsonnet.
If signup or recovery reports a discovery timeout, verify the server address and availability with the operator.
For a certificate error, verify the profile and certificate with the operator before you continue.

## Register a spare YubiKey

Use two different test YubiKeys that meet the requirements above.
Connect both keys. Unlock the owner account with the original key.
Run the same client and agent version. An older agent cannot register a spare with this command.

1. Run `ikc yubikey explore`. Set `SPARE_SERIAL` to the hardware serial number of the spare.
   Run `ikc yubikey explore --serial "$SPARE_SERIAL"`.
   Select two different empty retired PIV slots. Set `SPARE_SLOT` and `SPARE_PQ_SLOT` to those slot numbers.
2. Select a unique name. Verify the owner, the name and the slots.

   ```sh
   ikc yubikey add-spare --check --name "Recovery key" \
     --serial "$SPARE_SERIAL" --slot "$SPARE_SLOT" --pq-slot "$SPARE_PQ_SLOT"
   ```

   This command does not request the spare's PIN or write keys.
   It cannot verify the PIN or the management key.
3. **The next command creates two permanent keys and gives the spare full owner access.**
   Verify the serial number and both slots again. Enter the spare's PIN at the hidden prompt.

   ```sh
   ikc yubikey add-spare --name "Recovery key" \
     --serial "$SPARE_SERIAL" --slot "$SPARE_SLOT" --pq-slot "$SPARE_PQ_SLOT"
   ikc key list --current-user-keys
   ikc vault unlock
   ikc vault checkpoint /shop/dev/API_KEY
   ikc key lock
   ```

   Both new keys require the PIN and allow use without a touch.
   If registration stops, inspect the slots and the account key list before you continue.
   The client cannot undo a PIV write. It refuses to use an occupied slot for a new spare.
4. Keep a private record of each device name, account key ID, hardware serial number and first slot.
   Keep the checkpoint in a separate trusted location.
   Disconnect the primary key. Test the spare on a clean client as described below.
   Store the spare separately after the test.

## Recover with a registered YubiKey

Use a key that you registered with this account before you lost access.
Get the original server profile. Transfer the checkpoint for the sample value from a trusted client through a separate channel.
Start the agent as in step 2. Set `SERIAL` and `PRIMARY_SLOT` to the registered key's serial number and first slot.
Set `CHECKPOINT` to that reference. Verify the device list before you enter the PIN.

```sh
ikc yubikey explore
ikc yubikey use --serial "$SERIAL" --slot "$PRIMARY_SLOT" --prompt-pin
ikc vault unlock
ikc vault get /shop/dev/API_KEY --if-checkpoint "$CHECKPOINT" --show
ikc key lock
```

Use this example with the sample value only. `--show` prints the plaintext.
The `use` command uses existing keys. Repeating signup can consume two more slots.
If you lost the original key, revoke it after you verify recovery with the spare.
Stop here for a routine spare test.

```sh
ikc yubikey unlock --prompt-pin
ikc key list --current-user-keys
```

For a lost key, continue with [Revoke the lost device and rekey each vault](#revoke-the-lost-device-and-rekey-each-vault).
After recovery, register and test a replacement spare.

## Recover with a phrase

While you still have owner access, run `ikc backup new` in a private terminal.
This command creates an owner key and displays its recovery phrase. Anyone with the phrase can use that key.
Store it offline, separately from your device. Keep it out of command arguments, terminal recordings and support reports.
Save a trusted checkpoint for your sample value separately.

On the replacement computer, start a clean agent with the verified server profile.
Set `CHECKPOINT` to the saved checkpoint from the trusted client.
Use the same account's recovery phrase at the hidden prompt. Confirm the server address.
Use `--show` only for the synthetic sample.

```sh
ikc backup use
ikc vault get /shop/dev/API_KEY --if-checkpoint "$CHECKPOINT" --show
```

Stop if the value or checkpoint differs. A recovery phrase loads a temporary account key.
To keep access on this computer, create a device key with a unique name and verify the active key.

```sh
ikc key device make-permanent --name replacement --role o
ikc key list --current-user-keys
```

Before you revoke the original device, verify the replacement after a full agent restart.
Keep the new device key and your recovery key. Do not reset an existing passphrase.

1. Run `ikc ctl shutdown`. Wait for the agent to exit.
2. Start the agent with the same replacement client home and verified profile.
3. If the account already had a passphrase, run `ikc passphrase unlock` before any other account command.
   Expect a prompt for the existing passphrase. Stop if the prompt does not appear or the unlock fails.
   An already unlocked agent can return success without a prompt. That result alone cannot verify protection.
4. Repeat the sample read with the saved checkpoint. Stop if it fails or the value differs.
   Check that `ikc key list --current-user-keys` marks the replacement key as active.

**Earlier software replacements.** An earlier client could store the replacement key without the account's passphrase protection.
An upgrade alone does not rewrite that key. If the prompt is missing after a full restart, pause the recovery.
Confirm that the replacement is active and that you know the existing account passphrase.
With the replacement unlocked, run `ikc skm set-mode passphrase` to protect its local key with that passphrase.
Repeat the restart and checkpoint checks above. Stop if any check fails. Keep your recovery phrase safe.

If you lost a device, continue below after you verify the replacement.

## Revoke the lost device and rekey each vault

Use your private record to identify the lost key in the list.
Stop if you cannot identify the lost key or if the list marks it as active.
Set `LOST_ID` to its account key ID. This ID differs from the hardware serial number.

**When the vault owner key changes, `rekey` keeps the values and removes every grant.**
This includes folder rules and grants for jobs. Direct team owners retain owner access.
Use a trusted record of intended permissions when you restore access.

Revoke the lost key once. Revocation cannot erase keys or copies of secrets from the missing device.

```sh
ikc key revoke "$LOST_ID"
```

Stop if a command fails. Rekey your personal vault if you have one.
Only YubiKey accounts run the `unlock` line in each block.

```sh
ikc vault unlock
ikc vault rekey
ikc vault grants
```

Repeat these commands for **every team vault where you are a direct owner**. Set `TEAM_ID` for each team.

```sh
ikc vault --workspace "$TEAM_ID" unlock
ikc vault --workspace "$TEAM_ID" rekey
ikc vault --workspace "$TEAM_ID" grants
```

Review each vault's remaining grants.
Replace exposed credentials. [Preview and confirm](#review-a-grant) each grant you still need to restore.
For a YubiKey account, unlock the correct workspace each time you switch vaults.

Verify the values after the last change. Save new trusted checkpoints for each affected value and [job export](#run-a-stateless-job).
For the personal sample, run `ikc vault checkpoint /shop/dev/API_KEY`.
For a team, use `ikc vault --workspace "$TEAM_ID" checkpoint PATH`.
Transfer the new checkpoints through a separate trusted channel. Keep `--if-checkpoint` on reads and exports that require them.
Run `ikc key lock` when you finish.

## Local files and software keys

- **Directories and logs.** New cache, configuration, log and custom `--socket` parent directories created by the client use mode `0700`. Pre-existing directories are left with their existing permissions so shared directories are never altered. Newly created log files (including `--log-out`, `--log-err` and rotated `.gz` archives) use mode `0600`.
- **Linux software keys without a passphrase.** On macOS and Windows, software device keys use the OS keychain or DPAPI. On Linux, creating a software device key without a passphrase stores it in the client config directory masked with a sibling `.noise` file (`0600`). Because the `.noise` file sits in the same directory, it does **not** protect against processes running under the same OS user or against an offline copy of the disk. The client warns when creating a `.noise`-masked key and in `ikc status`.
- **How to protect software keys on Linux:**
  - After initial signup, run `ikc passphrase set` once. After a restart, run `ikc passphrase unlock`.
  - Use full-disk encryption and run jobs under dedicated OS accounts with private (`0700`) home directories and sockets.
  - For human operators, prefer YubiKeys (`ikc signup --require-yubikey` plus `ikc yubikey add-spare`).

## What to trust

- **Client and agent.** The [agent](client/agent/vault.go) handles plaintext and keys.
  A process under your login can use an unlocked agent.
  Run restricted jobs under separate operating system accounts with separate client homes, sockets and identities.
  A YubiKey session covers one workspace for five minutes. The daily key can sign without a touch.
  Locking the vault leaves other FOKS account operations available.
- **Server.** The [client](client/libvault) encrypts names and values and verifies signatures.
  The server stores ciphertext and enforces requests. It can see IDs, sizes, versions, public keys, effective grants, expiry times and access patterns.
  A server outage can stop all vault operations. A server can withhold newer data.
- **New devices.** The [local cache](client/libclient/vault_checkpoint.go) records verified versions and hashes.
  A new device without a trusted checkpoint can accept an older signed value.
  Transfer the result of `ikc vault checkpoint PATH` through an independent trusted channel.
  Require it with `ikc vault get PATH --if-checkpoint "$CHECKPOINT"` before using the value.
  For a folder, use `ikc vault checkpoint --export FOLDER` and `ikc vault export FOLDER --if-checkpoint`.
  A job that starts with an empty client home is a new device on every run. Follow [Run a stateless job](#run-a-stateless-job).
- **Recipients.** A recipient can retain a value or key already received. A recipient can also guess names.
  Revoke grants, rotate vault keys and replace any exposed credentials.
  A recovery phrase can restore owner access. Protect it separately from the device.
- **Scope.** Vaults and legacy `kv` files have separate permissions. Use `ikc vault` for path grants.
  Only a human owner can create or delete secrets and manage grants. Machine accounts (`ikc-server invite --machine`) are job identities: they can enroll devices or YubiKeys for their own account and list, read, export or update secrets granted to them, and cannot create or own a personal vault, create teams, hold the team owner role or manage grants. An update grant includes read access.
  A folder grant includes future descendants. A folder named `prod` has the same rules as any other folder.

## Export a folder

Use a trusted device and private encrypted storage. The export file contains **plaintext**.
Use a new destination. The filesystem must support hard links.

```sh
mkdir -m 700 ./private-export
ikc vault export /shop/dev --out ./private-export/dev.json
```

Use `/` to select all eligible secrets. Add `--workspace "$TEAM_ID"` after `vault` for a team.
The export includes only descendants you can both list and read.
It omits name-only grants and read grants without list permission.
Use `ikc vault get PATH` for an exact read without list permission.
An empty selection fails. An invalid value stops the entire export.

Verify the exit status. The client never replaces an existing destination.
An interruption can leave a private temporary file with a name that starts with `.ikc-export-`.
Protect the directory. Delete unneeded copies.

The JSON object contains `format` (`ikc-vault-v1`), `host`, `workspace`, `folder` and `secrets`.
Each entry has a `path`, a `checkpoint` and `value_base64` for the exact bytes.
Base64 provides no encryption. The client verifies the records before export. The JSON file itself has no signature.
The file contains no grants, account keys or history. Keep separate backups for server recovery.

### Run a stateless job

A job that starts with an empty `FOKS_HOME` has no local checkpoints.
The FOKS Merkle tree does not anchor the vault head. On first use, the client can accept an older signed value.
Store the expected export checkpoint with the job configuration to require an exact match.

1. Set `WORKSPACE` to the user or team ID that owns the vault.
   On a trusted device with current data, use the job identity to print the folder checkpoint.

   ```sh
   ikc vault --workspace "$WORKSPACE" checkpoint --export /shop/prod/deploy
   ```

   You can use the owner account if the job can list and read every secret in the folder.
   The command prints only the checkpoint.
2. Save the result as `IKC_CHECKPOINT` in the job configuration.
   Protect it from unauthorized changes. Do not fetch it from the server at the start of each job.
3. In the job, use a new file in a private directory and require the saved checkpoint.

   ```sh
   ikc vault --workspace "$WORKSPACE" export /shop/prod/deploy \
     --if-checkpoint "$IKC_CHECKPOINT" --out "$PRIVATE_DIR/deploy.json"
   ```

4. Stop the job if the command fails. A mismatch writes no file.
   Verify changes on the trusted device before you update the saved checkpoint.
   Keep `--if-checkpoint` in the job.

The checkpoint covers the folder, the selected paths and each signed value record.
Even a newer value, a grant change or a key rotation can require a new checkpoint.
An agent that lacks checkpoint support cannot perform this export.

## Review a grant

The owner must confirm every new or wider grant, including production access.
Server operators need the same owner access. For a team, use a direct team owner's account.
For a YubiKey account, unlock the selected workspace before review.
Use `ikc vault unlock` for your vault or `ikc vault --workspace "$TEAM_ID" unlock` for a team.
The client requires a matching preview token. This check helps prevent mistakes.
It requires no YubiKey touch and cannot prove that a person reviewed the grant.
Jobs can still read values under an existing grant without owner confirmation.

Run `ikc vault id` in each account and verify the IDs independently.
Omit `--workspace` to use your own vault. Omit `--expires` for a grant without a deadline.
The client rejects an empty value for either option.
The preview and `ikc vault grants` show each path in quotes, with non-ASCII characters escaped as `\u` codes.
A path with an escape code is a different path from its plain spelling. Check each code.
The client refuses new names with invisible characters or with a space at the start or end of a component.
An earlier client could create such names. You can still read, revoke and delete them.
After a member leaves a team or changes roles, an owner must run `ikc vault --workspace "$TEAM_ID" rekey`.
Rekeying rotates all value keys. If the owner key generation stays the same, it removes expired grants and grants tied to past memberships.
If the owner key generation changes, [rekey removes every grant](#revoke-the-lost-device-and-rekey-each-vault).
Review the remaining grants. A returning member or a member with a new role needs a new grant unless they became an owner.

On a private host, use `ikc vault share-identity` if the accounts cannot verify each other.
This operation gives the named party persistent access to your public identity.

### Give a reader access to one personal secret

As the owner, set `READER_ID` to the intended recipient's ID.
Preview access to the sample from your first vault.

```sh
ikc vault grant /shop/dev/API_KEY "$READER_ID" --dry-run
```

Check the workspace, recipient, path, permissions and expiry. Expect one match, read access only and no expiry.
If the preview is correct, set `PREVIEW` to its token.
Repeat the command with the same inputs. Replace `--dry-run` with `--if-preview "$PREVIEW"`.

```sh
ikc vault grant /shop/dev/API_KEY "$READER_ID" --if-preview "$PREVIEW"
ikc vault grants
```

The reader can now read this exact value in the owner's workspace.
Run `ikc vault revoke /shop/dev/API_KEY "$READER_ID"` to remove the grant.
To widen access, revoke the old rule first. Preview and confirm the replacement.

Without `--dry-run` or `--if-preview`, a valid grant command shows the preview and exits with a confirmation error.
It saves nothing. If the directory, rule, account, workspace, keys or recipient membership change, review a fresh preview.
Changing a secret's value alone leaves the preview valid.

### Give a team deployment job read access

Use a synthetic secret at `/shop/prod/deploy/TOKEN` in the team vault.
Set `TEAM_ID` to the team ID and `DEPLOY_ID` to the job's account ID.
The job must be a direct non-owner team member on the same host (machine accounts cannot hold the team owner role).
As the team owner, preview the exact path.

```sh
ikc vault --workspace "$TEAM_ID" grant /shop/prod/deploy/TOKEN "$DEPLOY_ID" --dry-run
```

Check the team ID and recipient. Verify one matching path, read access only and no expiry.
Set `PREVIEW` to this preview's token only after review.

```sh
ikc vault --workspace "$TEAM_ID" grant /shop/prod/deploy/TOKEN "$DEPLOY_ID" --if-preview "$PREVIEW"
ikc vault --workspace "$TEAM_ID" grants
```

**A folder grant covers all current and future descendants, even if the folder is empty today.**
For example, a grant on `/shop` with `--folder` includes both `/shop/dev` and `/shop/prod`.
Future matching secrets inherit that access without another confirmation.

This client derives from FOKS. Keep the [upstream notice](LICENSE) with the source.
