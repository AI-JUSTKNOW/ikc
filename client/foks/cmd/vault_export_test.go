package cmd

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIkcVaultExportPublication(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	require.NoError(t, err)
	defer root.Close()
	const name = "export.json"
	const other = "competing file"
	err = writeVaultExport(root, name, func(w io.Writer) error {
		_, err := io.WriteString(w, "incomplete")
		require.NoError(t, err)
		require.NoFileExists(t, filepath.Join(dir, name))
		return io.ErrShortWrite
	})
	require.ErrorIs(t, err, io.ErrShortWrite)
	files, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Empty(t, files)
	// Create the competing file *during* a successful write.
	err = writeVaultExport(root, name, func(w io.Writer) error {
		if _, err := io.WriteString(w, "complete"); err != nil {
			return err
		}
		return root.WriteFile(name, []byte(other), 0600)
	})
	require.ErrorIs(t, err, os.ErrExist)
	if runtime.GOOS != "windows" {
		// Windows can require a separate privilege to create a symlink.
		require.NoError(t, root.Symlink(name, "link"))
		err = writeVaultExport(root, "link", func(w io.Writer) error {
			_, err := io.WriteString(w, "complete")
			return err
		})
		require.ErrorIs(t, err, os.ErrExist)
		info, err := root.Lstat("link")
		require.NoError(t, err)
		require.True(t, info.Mode()&os.ModeSymlink != 0)
		require.NoError(t, root.Remove("link"))
	}
	data, err := root.ReadFile(name)
	require.NoError(t, err)
	require.True(t, string(data) == other)
	files, err = os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, files, 1)
}
