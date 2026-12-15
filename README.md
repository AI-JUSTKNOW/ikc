# ikc (It Keeps Credentials)

`ikc` is the open-source client for a self-hosted, end-to-end encrypted secrets vault for developers and small teams, published by AI JUSTKNOW, LLC.

Each client uses FOKS identities, a local agent (`ikc agent`), and optional YubiKey hardware keys. The same executable supports the compatibility command name `foks` for existing scripts.

The client source in this repository is licensed under the [MIT License](LICENSE). The self-hosted Linux server (`ikc-server`) is closed source and distributed separately as a binary; see [ikc.app](https://ikc.app) and [GitHub Releases](https://github.com/AI-JUSTKNOW/ikc/releases). Use synthetic data during the open beta.

## Getting Started

- **Downloads and verification:** Signed beta archives, checksums, and Minisign signatures are published on [GitHub Releases](https://github.com/AI-JUSTKNOW/ikc/releases). Follow [Verify a download before installation](CLIENT.md#verify-a-download-before-installation) before installing a release binary.
- **Usage guide:** See [CLIENT.md](CLIENT.md) for onboarding (`ikc quickstart`), YubiKey setup, spare YubiKey registration, recovery phrases, vault grants, folder export, and stateless jobs.
- **Manual page:** See [client/foks/foks.1](client/foks/foks.1).

## Build from Source

Prerequisites:

- Go 1.26.12 and a C compiler
- On macOS: Apple Command Line Tools
- On Linux: `pkg-config` and `libpcsclite-dev` (plus `pcscd` at runtime for YubiKey support)

Build `ikc` and `foks` and run the client test suite with mock YubiKeys:

```sh
export GOWORK=off GOTOOLCHAIN=local CGO_ENABLED=1 USE_REAL_YUBIKEY=0
go build -mod=readonly -trimpath -buildvcs=false -o ./build/ikc ./client/foks
go build -mod=readonly -trimpath -buildvcs=false -o ./build/foks ./client/foks
./build/ikc vault --help
go test -mod=readonly -count=1 ./client/... ./lib/... ./proto/...
```

See [Build and inspect the client](CLIENT.md#build-and-inspect-the-client) for reproducible build checks and regenerating the Snowpack protocol bindings from `proto-src/`.

## Repository Layout

- `client/` — CLI entrypoint (`client/foks`), local agent (`client/agent`), client/vault/KV/YubiKey libraries, and local SQLite schemas
- `lib/` — Shared client cryptography, chain, Merkle, team, and vault policy libraries
- `proto-src/` and `proto/` — Public Snowpack protocol schemas (`lib`, `lcl`, `rem`) and generated Go bindings
- `CLIENT.md` — Client guide, security model, recovery procedures, and grant review workflow

## License and Attribution

This client derives from [FOKS](https://github.com/foks-proj/go-foks) (MIT). See [LICENSE](LICENSE), [NOTICE](NOTICE), and [THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES).
