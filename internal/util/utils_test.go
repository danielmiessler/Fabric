package util

import (
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"testing"
)

// expectedAbsolutePath mirrors GetAbsolutePath's contract for an already
// expanded path: absolute, with symlinks resolved when the path exists.
func expectedAbsolutePath(t *testing.T, path string) string {
	t.Helper()
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("filepath.Abs(%q) failed: %v", path, err)
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved
	}
	return abs
}

func currentHomeDir(t *testing.T) string {
	t.Helper()
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skipf("cannot determine user home directory: %v", err)
	}
	if home == "" {
		t.Skip("user home directory is empty")
	}
	return home
}

func TestGetAbsolutePathTilde(t *testing.T) {
	home := currentHomeDir(t)
	missingRel := filepath.Join("fabric-tilde-test-nonexistent", "sub", "file.txt")

	testCases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "bare tilde",
			input: "~",
			want:  expectedAbsolutePath(t, home),
		},
		{
			name:  "tilde with separator",
			input: "~" + string(filepath.Separator),
			want:  expectedAbsolutePath(t, home),
		},
		{
			name:  "tilde slash path",
			input: "~" + string(filepath.Separator) + missingRel,
			want:  expectedAbsolutePath(t, filepath.Join(home, missingRel)),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := GetAbsolutePath(tc.input)
			if err != nil {
				t.Fatalf("GetAbsolutePath(%q) returned error: %v", tc.input, err)
			}
			if got != tc.want {
				t.Errorf("GetAbsolutePath(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestGetAbsolutePathTildeUserCurrent(t *testing.T) {
	current, err := user.Current()
	if err != nil {
		t.Skipf("cannot determine current user: %v", err)
	}
	username := current.Username
	if username == "" {
		t.Skip("current user has no username")
	}
	if strings.ContainsAny(username, `/\`) {
		// Qualified user names containing a path separator cannot be written
		// in tilde-user form.
		t.Skipf("current username %q contains a path separator", username)
	}

	lookedUp, err := user.Lookup(username)
	if err != nil {
		t.Skipf("cannot look up current user %q: %v", username, err)
	}
	if lookedUp.HomeDir == "" {
		t.Skipf("current user %q has no home directory", username)
	}

	missingRel := filepath.Join("fabric-tilde-test-nonexistent", "file.txt")

	t.Run("bare tilde user", func(t *testing.T) {
		input := "~" + username
		got, err := GetAbsolutePath(input)
		if err != nil {
			t.Fatalf("GetAbsolutePath(%q) returned error: %v", input, err)
		}
		want := expectedAbsolutePath(t, lookedUp.HomeDir)
		if got != want {
			t.Errorf("GetAbsolutePath(%q) = %q, want %q", input, got, want)
		}
	})

	t.Run("tilde user with path", func(t *testing.T) {
		input := "~" + username + string(filepath.Separator) + missingRel
		got, err := GetAbsolutePath(input)
		if err != nil {
			t.Fatalf("GetAbsolutePath(%q) returned error: %v", input, err)
		}
		want := expectedAbsolutePath(t, filepath.Join(lookedUp.HomeDir, missingRel))
		if got != want {
			t.Errorf("GetAbsolutePath(%q) = %q, want %q", input, got, want)
		}
	})
}

func TestGetAbsolutePathUnknownTildeUser(t *testing.T) {
	home := currentHomeDir(t)
	const username = "fabricnonexistentuserxyz2421"
	if _, err := user.Lookup(username); err == nil {
		t.Skipf("test user %q unexpectedly exists on this system", username)
	}

	inputs := []string{
		"~" + username,
		"~" + username + string(filepath.Separator) + "file.txt",
	}

	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			got, err := GetAbsolutePath(input)
			if err == nil {
				t.Fatalf("GetAbsolutePath(%q) = %q, want an error", input, got)
			}
			if got == filepath.Clean(home) ||
				strings.HasPrefix(got, filepath.Clean(home)+string(filepath.Separator)) {
				t.Errorf("GetAbsolutePath(%q) = %q, must not point under current home %q", input, got, home)
			}
		})
	}
}

func TestGetAbsolutePathPlainPaths(t *testing.T) {
	t.Run("empty path", func(t *testing.T) {
		if got, err := GetAbsolutePath(""); err == nil {
			t.Errorf("GetAbsolutePath(%q) = %q, want an error", "", got)
		}
	})

	t.Run("relative path", func(t *testing.T) {
		input := filepath.Join("some", "relative", "path.txt")
		got, err := GetAbsolutePath(input)
		if err != nil {
			t.Fatalf("GetAbsolutePath(%q) returned error: %v", input, err)
		}
		want := expectedAbsolutePath(t, input)
		if got != want {
			t.Errorf("GetAbsolutePath(%q) = %q, want %q", input, got, want)
		}
	})

	t.Run("absolute path", func(t *testing.T) {
		input := filepath.Join(t.TempDir(), "nested", "file.txt")
		got, err := GetAbsolutePath(input)
		if err != nil {
			t.Fatalf("GetAbsolutePath(%q) returned error: %v", input, err)
		}
		if got != input {
			t.Errorf("GetAbsolutePath(%q) = %q, want %q", input, got, input)
		}
	})
}

func TestGetAbsolutePathMissingPathFallback(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist", "file.txt")
	abs, err := filepath.Abs(missing)
	if err != nil {
		t.Fatalf("filepath.Abs(%q) failed: %v", missing, err)
	}

	got, err := GetAbsolutePath(missing)
	if err != nil {
		t.Fatalf("GetAbsolutePath(%q) returned error: %v", missing, err)
	}
	if got != abs {
		t.Errorf("GetAbsolutePath(%q) = %q, want unresolved absolute path %q", missing, got, abs)
	}
}

func TestGetAbsolutePathSymlinkResolution(t *testing.T) {
	base := t.TempDir()
	target := filepath.Join(base, "target")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatalf("os.Mkdir(%q) failed: %v", target, err)
	}
	link := filepath.Join(base, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("cannot create symlink on this system: %v", err)
	}

	got, err := GetAbsolutePath(link)
	if err != nil {
		t.Fatalf("GetAbsolutePath(%q) returned error: %v", link, err)
	}
	want := expectedAbsolutePath(t, target)
	if got != want {
		t.Errorf("GetAbsolutePath(%q) = %q, want resolved target %q", link, got, want)
	}
}
