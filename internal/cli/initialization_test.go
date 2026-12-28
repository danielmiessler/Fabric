package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// The new .env file holds API keys, so it must not be readable by other users.
func TestEnsureEnvFileIsPrivate(t *testing.T) {
	// Windows has no POSIX file modes, so the checks below do not apply there.
	if runtime.GOOS == "windows" {
		t.Skip("POSIX file modes")
	}
	// A fresh home: the config folder does not exist yet.
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	must(t, ensureEnvFile())

	configDir := filepath.Join(home, ".config", "fabric")
	info, err := os.Stat(filepath.Join(configDir, ".env"))
	must(t, err)
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf(".env mode = %o, want 600", got)
	}
	dir, err := os.Stat(configDir)
	must(t, err)
	if got := dir.Mode().Perm(); got&0o077 != 0 {
		t.Errorf("config folder mode = %o, want no access for group or others", got)
	}
}
