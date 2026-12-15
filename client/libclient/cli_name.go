package libclient

import (
	"os"
	"path/filepath"
	"strings"
)

// CLIName is for display only. Keep AppName unchanged for existing profiles,
// sockets, keychains and environment variables. Never print an arbitrary argv[0]
// in a command that a user might paste into a shell.
func CLIName() string {
	name := filepath.Base(os.Args[0])
	if name == "foks" || strings.EqualFold(name, "foks.exe") {
		return "foks"
	}
	return "ikc"
}
