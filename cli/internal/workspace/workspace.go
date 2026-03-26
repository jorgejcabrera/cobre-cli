package workspace

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

var ErrNotSet = errors.New("workspace not set: run 'cobre workspace <team-name>' first")

func path() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".cobre", "workspace"), nil
}

// Set persists the team name to ~/.cobre/workspace.
func Set(name string) error {
	p, err := path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(name), 0o644)
}

// Get reads the active team name from ~/.cobre/workspace.
func Get() (string, error) {
	p, err := path()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return "", ErrNotSet
	}
	if err != nil {
		return "", err
	}
	team := strings.TrimSpace(string(data))
	if team == "" {
		return "", ErrNotSet
	}
	return team, nil
}
