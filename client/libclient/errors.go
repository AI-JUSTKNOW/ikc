// Copyright (c) 2025 ne43, Inc.
// Licensed under the MIT License. See LICENSE in the project root for details.

package libclient

import (
	"errors"
	"fmt"

	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/proto/lcl"
	"github.com/foks-proj/go-snowpack-rpc/rpc"
)

func ErrToStringCLI(e error) string {

	switch {
	case e == nil:
		return ""
	case core.IsSSOAuthError(e):
		return "Your identity provider signed you out. Run `" + CLIName() + " sso login`"
	case errors.Is(e, core.YubiDefaultPINError{}):
		return "Change the default YubiKey PIN with `" + CLIName() + " yubikey set-pin`"
	case errors.Is(e, core.YubiPINRequredError{}):
		return "Enter your YubiKey PIN with `" + CLIName() + " yubikey unlock --prompt-pin`"
	default:

		switch te := e.(type) {
		case core.KVNoentOnWriteError:
			return fmt.Sprintf("directory '%s' not found in path traversal; try the --mkdir-p flag to create parent directories along path",
				te.Path.String())
		case rpc.MethodV2NotFoundError:
			if te.ProtID == lcl.YubiProtocolID {
				return "The running agent does not support this YubiKey command. Restart the agent with the same version as the client. Keep your original profile and backup settings."
			}
		case core.AgentConnectError:
			return fmt.Sprintf(
				"could not connect to the local agent at %s. In another terminal, run `%s agent --profile ./client.json` with your verified server profile",
				te.Path.String(), CLIName(),
			)

		case core.KVAbsPathError:
			if IsGitBashEnv() && IsWindowsDrivePath(te.Path) {
				return "Need an absolute path unix-style path (e.g. /a/b/c) but got \"" +
					te.Path.String() + "\"; note that Git Bash translates unix-style paths " +
					"to absolute Windows-style paths, but you can use " +
					"a leading double-slash (e.g., //path/to/my/key) to avoid this behavior"
			}
		}

		return e.Error()
	}
}
