package workspace_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jorgecabrera/cobre-cli/cli/internal/workspace"
)

func TestSet_WritesTeamName(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	err := workspace.Set("platform")
	require.NoError(t, err)

	data, err := os.ReadFile(filepath.Join(tmp, ".cobre", "workspace"))
	require.NoError(t, err)
	assert.Equal(t, "platform", string(data))
}

func TestSet_CreatesDirectoryIfMissing(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	err := workspace.Set("payments")
	require.NoError(t, err)

	_, err = os.Stat(filepath.Join(tmp, ".cobre"))
	assert.NoError(t, err)
}

func TestGet_ReturnsTeamName(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	require.NoError(t, workspace.Set("my-team"))

	team, err := workspace.Get()
	require.NoError(t, err)
	assert.Equal(t, "my-team", team)
}

func TestGet_NotSet_WhenFileDoesNotExist(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	_, err := workspace.Get()
	assert.ErrorIs(t, err, workspace.ErrNotSet)
}

func TestGet_NotSet_WhenFileIsEmpty(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	dir := filepath.Join(tmp, ".cobre")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "workspace"), []byte("   "), 0o644))

	_, err := workspace.Get()
	assert.ErrorIs(t, err, workspace.ErrNotSet)
}

func TestSetAndGet_RoundTrip(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	teams := []string{"alpha", "beta", "gamma"}
	for _, team := range teams {
		require.NoError(t, workspace.Set(team))
		got, err := workspace.Get()
		require.NoError(t, err)
		assert.Equal(t, team, got)
	}
}
