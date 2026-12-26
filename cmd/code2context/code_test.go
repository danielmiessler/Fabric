package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScanFiles(t *testing.T) {
	tmpDir := t.TempDir()

	file1 := filepath.Join(tmpDir, "test1.go")
	file2 := filepath.Join(tmpDir, "test2.go")
	subDir := filepath.Join(tmpDir, "subdir")
	file3 := filepath.Join(subDir, "test3.go")

	require.NoError(t, os.WriteFile(file1, []byte("package main\n"), 0644))
	require.NoError(t, os.WriteFile(file2, []byte("package main\n\nfunc main() {}\n"), 0644))
	require.NoError(t, os.MkdirAll(subDir, 0755))
	require.NoError(t, os.WriteFile(file3, []byte("package subdir\n"), 0644))

	files := []string{file1, file3}
	instructions := "Test instructions"

	jsonData, err := ScanFiles(files, instructions)
	require.NoError(t, err)

	var result []any
	err = json.Unmarshal(jsonData, &result)
	require.NoError(t, err)
	assert.Len(t, result, 3) // directory, report, instructions

	report := result[1].(map[string]any)
	assert.Equal(t, "report", report["type"])
	assert.Equal(t, float64(2), report["files"])

	instr := result[2].(map[string]any)
	assert.Equal(t, "instructions", instr["type"])
	assert.Equal(t, "Test instructions", instr["details"])
}

func TestScanFilesSkipsDirectories(t *testing.T) {
	tmpDir := t.TempDir()

	file1 := filepath.Join(tmpDir, "test.go")
	subDir := filepath.Join(tmpDir, "subdir")

	require.NoError(t, os.WriteFile(file1, []byte("package main\n"), 0644))
	require.NoError(t, os.MkdirAll(subDir, 0755))

	files := []string{file1, subDir}

	jsonData, err := ScanFiles(files, "test")
	require.NoError(t, err)

	var result []any
	err = json.Unmarshal(jsonData, &result)
	require.NoError(t, err)

	report := result[1].(map[string]any)
	assert.Equal(t, float64(1), report["files"])
}

func TestScanFilesNonExistentFile(t *testing.T) {
	files := []string{"/nonexistent/file.go"}
	_, err := ScanFiles(files, "test")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "error accessing file")
}

func TestScanDirectory(t *testing.T) {
	tmpDir := t.TempDir()

	file1 := filepath.Join(tmpDir, "main.go")
	require.NoError(t, os.WriteFile(file1, []byte("package main\n"), 0644))

	jsonData, err := ScanDirectory(tmpDir, 3, "Test instructions", []string{})
	require.NoError(t, err)

	var result []any
	err = json.Unmarshal(jsonData, &result)
	require.NoError(t, err)
	assert.Len(t, result, 3)

	instr := result[2].(map[string]any)
	assert.Equal(t, "Test instructions", instr["details"])
}

// TestScanDirectory_IgnorePatternSpacesAndEmpty checks the patterns of the
// -ignore flag, which main splits at each comma. Space after a comma must not
// stop a pattern from matching, and an empty pattern (from -ignore "" or a
// trailing comma) must not skip the whole project.
func TestScanDirectory_IgnorePatternSpacesAndEmpty(t *testing.T) {
	tests := []struct {
		name   string
		ignore string
	}{
		{"space after comma", "node_modules, dist"},
		{"trailing comma", "node_modules,dist,"},
		{"empty pattern in the middle", "node_modules,,dist"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			for _, name := range []string{
				"main.go",
				"dist/bundle.js",
				"node_modules/pkg/index.js",
			} {
				path := filepath.Join(root, filepath.FromSlash(name))
				require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
				require.NoError(t, os.WriteFile(path, []byte("text of "+name), 0o600))
			}

			out, err := ScanDirectory(root, 3, "", strings.Split(tt.ignore, ","))
			require.NoError(t, err)

			assert.Contains(t, string(out), "text of main.go")
			assert.NotContains(t, string(out), "text of dist/bundle.js")
			assert.NotContains(t, string(out), "text of node_modules")

			var result []map[string]any
			require.NoError(t, json.Unmarshal(out, &result))
			assert.Equal(t, float64(1), result[1]["files"])
		})
	}

	t.Run("empty flag value", func(t *testing.T) {
		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\n"), 0o600))

		out, err := ScanDirectory(root, 3, "", strings.Split("", ","))
		require.NoError(t, err)
		assert.Contains(t, string(out), "package main")
	})
}

// TestScanDirectory_SkipsSymlinks checks that ScanDirectory does not follow a
// symlink to a file outside the project.
func TestScanDirectory_SkipsSymlinks(t *testing.T) {
	project := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(project, "main.go"), []byte("package main"), 0o600))

	outsideDir := t.TempDir()
	target := filepath.Join(outsideDir, "target.txt")
	require.NoError(t, os.WriteFile(target, []byte("OUTSIDE-FILE-TEXT"), 0o600))

	if err := os.Symlink(target, filepath.Join(project, "link.txt")); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}

	out, err := ScanDirectory(project, 10, "", nil)
	require.NoError(t, err)
	assert.NotContains(t, string(out), "OUTSIDE-FILE-TEXT", "symlink target is in the output")
	assert.Contains(t, string(out), "package main")
}

// TestScanDirectory_GitInRootPath checks that ".git" in the name of the project
// folder or of a parent folder does not hide the files of the project.
func TestScanDirectory_GitInRootPath(t *testing.T) {
	tests := []struct {
		name string
		root string
	}{
		{"no match in root path", "mysite"},
		{"project folder", "mysite.github.io"},
		{"parent folder", filepath.Join("my.gitlab-projects", "app")},
		{"worktree in a bare repository folder", filepath.Join("app.git", "main")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), tt.root)
			for _, name := range []string{
				"main.go",
				"docs/guide.md",
				".git/config",
				".github/workflows/ci.yml",
				".gitignore",
				"docs/.gitkeep",
			} {
				path := filepath.Join(root, filepath.FromSlash(name))
				require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
				require.NoError(t, os.WriteFile(path, []byte("text of "+name), 0o600))
			}

			out, err := ScanDirectory(root, 3, "", nil)
			require.NoError(t, err)

			assert.Contains(t, string(out), "text of main.go")
			assert.Contains(t, string(out), "text of docs/guide.md")
			assert.NotContains(t, string(out), "text of .git")
			assert.NotContains(t, string(out), "text of docs/.gitkeep")

			var result []map[string]any
			require.NoError(t, json.Unmarshal(out, &result))
			assert.Equal(t, float64(2), result[1]["files"])
		})
	}
}

// TestScanDirectory_GitMetadataRoot checks that a root folder that is a .git
// folder, or is in one, does not put git metadata in the output.
func TestScanDirectory_GitMetadataRoot(t *testing.T) {
	repo := t.TempDir()
	for _, name := range []string{".git/config", ".git/refs/heads/main"} {
		path := filepath.Join(repo, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte("git metadata"), 0o600))
	}

	for _, root := range []string{".git", filepath.Join(".git", "refs")} {
		t.Run(root, func(t *testing.T) {
			out, err := ScanDirectory(filepath.Join(repo, root), 3, "", nil)
			require.NoError(t, err)
			assert.NotContains(t, string(out), "git metadata")
		})
	}

	t.Run("current folder in .git", func(t *testing.T) {
		t.Chdir(filepath.Join(repo, ".git"))
		out, err := ScanDirectory(".", 3, "", nil)
		require.NoError(t, err)
		assert.NotContains(t, string(out), "git metadata")
	})
}

// TestScanDirectory_GitRootPathWithIgnoreList checks the root path fix and the
// -ignore pattern fix together. The patterns stay substrings of the relative path.
func TestScanDirectory_GitRootPathWithIgnoreList(t *testing.T) {
	root := filepath.Join(t.TempDir(), "mysite.github.io")
	for _, name := range []string{
		"index.html",
		"dist/bundle.js",
		"node_modules/pkg/index.js",
		".git/config",
	} {
		path := filepath.Join(root, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte("text of "+name), 0o600))
	}

	out, err := ScanDirectory(root, 3, "", strings.Split(" modules , ,dist,", ","))
	require.NoError(t, err)

	assert.Contains(t, string(out), "text of index.html")
	assert.NotContains(t, string(out), "text of dist")
	assert.NotContains(t, string(out), "text of node_modules")
	assert.NotContains(t, string(out), "text of .git")

	var result []map[string]any
	require.NoError(t, json.Unmarshal(out, &result))
	assert.Equal(t, float64(1), result[1]["files"])
}
