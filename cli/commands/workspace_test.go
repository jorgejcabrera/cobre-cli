package commands_test

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jorgecabrera/cobre-cli/cli/commands"
)

// captureStdout replaces os.Stdout with a pipe, calls fn, then returns whatever was written.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	require.NoError(t, err)

	old := os.Stdout
	os.Stdout = w
	t.Cleanup(func() { os.Stdout = old })

	fn()

	w.Close()
	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

func TestWorkspaceCommand_SetsTeam(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	cmd := commands.NewWorkspaceCommand()
	cmd.SetArgs([]string{"platform"})

	out := captureStdout(t, func() {
		err := cmd.Execute()
		require.NoError(t, err)
	})

	assert.Contains(t, out, `workspace set to "platform"`)

	data, err := os.ReadFile(filepath.Join(tmp, ".cobre", "workspace"))
	require.NoError(t, err)
	assert.Equal(t, "platform", string(data))
}

func TestWorkspaceCommand_RequiresExactlyOneArg(t *testing.T) {
	cmd := commands.NewWorkspaceCommand()

	t.Run("no args", func(t *testing.T) {
		cmd.SetArgs([]string{})
		err := cmd.Execute()
		assert.Error(t, err)
	})

	t.Run("too many args", func(t *testing.T) {
		cmd.SetArgs([]string{"team-a", "team-b"})
		err := cmd.Execute()
		assert.Error(t, err)
	})
}
