package fsdb

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/joho/godotenv"
)

func TestDb_Configure(t *testing.T) {
	dir := t.TempDir()
	db := NewDb(dir)
	err := db.Configure()
	if err == nil {
		t.Fatalf("db is configured, but must not be at empty dir: %v", dir)
	}
	if db.IsEnvFileExists() {
		t.Fatalf("db file exists, but must not be at empty dir: %v", dir)
	}

	err = db.SaveEnv("")
	if err != nil {
		t.Fatalf("db can't save env for empty conf.: %v", err)
	}

	err = db.Configure()
	if err != nil {
		t.Fatalf("db is not configured, but shall be after save: %v", err)
	}
}

func TestDb_LoadEnvFile(t *testing.T) {
	dir := t.TempDir()
	db := NewDb(dir)
	content := "KEY=VALUE\n"
	err := os.WriteFile(db.EnvFilePath, []byte(content), 0644)
	if err != nil {
		t.Fatalf("failed to write .env file: %v", err)
	}
	err = db.LoadEnvFile()
	if err != nil {
		t.Errorf("failed to load .env file: %v", err)
	}
}

func TestDb_SaveEnv(t *testing.T) {
	dir := t.TempDir()
	db := NewDb(dir)
	content := "KEY=VALUE\n"
	err := db.SaveEnv(content)
	if err != nil {
		t.Errorf("failed to save .env file: %v", err)
	}
	if _, err := os.Stat(db.EnvFilePath); os.IsNotExist(err) {
		t.Errorf("expected .env file to be saved")
	}
	assertEnvMode(t, db.EnvFilePath)
}

// SaveEnv changes only the settings with a new value and removes a setting that
// the user reset. The rest of the file stays as the user wrote it.
func TestDb_SaveEnv_KeepsOtherLines(t *testing.T) {
	db := NewDb(t.TempDir())
	before := `# work account
OPENAI_API_KEY=old
OPENAI_API_BASE_URL="https://proxy.example.com/v1" # EU
# key for fabric --serve
FABRIC_API_KEY=0123456789
export FABRIC_MODEL_SUMMARIZE='OpenAI|gpt-4o'

NOTE="two
lines"
NO_VALUE=
OPENAI_API_KEY=duplicate
YOUTUBE_API_KEY=reset-by-the-user`
	if err := os.WriteFile(db.EnvFilePath, []byte(before), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NO_VALUE", "")
	t.Setenv("YOUTUBE_API_KEY", "") // what a reset in the setup does

	settings := "DEFAULT_VENDOR=OpenAI\nOPENAI_API_KEY=new\nOPENAI_API_BASE_URL=https://proxy.example.com/v1\n"
	want := `DEFAULT_VENDOR=OpenAI
# work account
OPENAI_API_KEY=new
OPENAI_API_BASE_URL="https://proxy.example.com/v1" # EU
# key for fabric --serve
FABRIC_API_KEY=0123456789
export FABRIC_MODEL_SUMMARIZE='OpenAI|gpt-4o'

NOTE="two
lines"
NO_VALUE=
`
	// The second save must not change the file again.
	for range 2 {
		if err := db.SaveEnv(settings); err != nil {
			t.Fatalf("SaveEnv() error = %v", err)
		}
		after, err := os.ReadFile(db.EnvFilePath)
		if err != nil {
			t.Fatal(err)
		}
		if string(after) != want {
			t.Fatalf("SaveEnv() wrote:\n%s\nwant:\n%s", after, want)
		}
	}
	assertEnvMode(t, db.EnvFilePath)
}

func TestDb_SaveEnv_CorruptFile(t *testing.T) {
	db := NewDb(t.TempDir())
	before := "FABRIC_API_KEY=\"no closing quote\n"
	if err := os.WriteFile(db.EnvFilePath, []byte(before), 0600); err != nil {
		t.Fatal(err)
	}

	if err := db.SaveEnv("OPENAI_API_KEY=new\n"); err == nil {
		t.Error("SaveEnv() error = nil, want corrupt-file error")
	}
	if after, err := os.ReadFile(db.EnvFilePath); err != nil || string(after) != before {
		t.Errorf("file = %q, error %v, want no change", after, err)
	}
}

// A pasted value with a stray quote must not make the file unreadable.
func TestDb_SaveEnv_InvalidValue(t *testing.T) {
	db := NewDb(t.TempDir())
	before := "FABRIC_API_KEY=server\nOPENAI_API_KEY=old\n"
	if err := os.WriteFile(db.EnvFilePath, []byte(before), 0600); err != nil {
		t.Fatal(err)
	}

	if err := db.SaveEnv("OPENAI_API_KEY=\"sk-new\",\n"); err == nil {
		t.Error("SaveEnv() error = nil, want an error for the value")
	}
	if after, err := os.ReadFile(db.EnvFilePath); err != nil || string(after) != before {
		t.Fatalf("file = %q, error %v, want no change", after, err)
	}

	if err := db.SaveEnv("OPENAI_API_KEY=sk-new\n"); err != nil {
		t.Fatalf("SaveEnv() error = %v", err)
	}
	if after, err := os.ReadFile(db.EnvFilePath); err != nil || string(after) != "FABRIC_API_KEY=server\nOPENAI_API_KEY=sk-new\n" {
		t.Errorf("file = %q, error %v", after, err)
	}
}

func TestDb_UpdateEnvVars(t *testing.T) {
	dir := t.TempDir()
	db := NewDb(dir)
	if err := db.SaveEnv("KEEP=old\nCODEX_REFRESH_TOKEN=stale\n"); err != nil {
		t.Fatalf("SaveEnv() error = %v", err)
	}

	if err := db.UpdateEnvVars(map[string]string{
		"CODEX_REFRESH_TOKEN": "rotated",
		"CODEX_ACCESS_TOKEN":  "fresh",
	}); err != nil {
		t.Fatalf("UpdateEnvVars() error = %v", err)
	}

	parsed, err := godotenv.Read(db.EnvFilePath)
	if err != nil {
		t.Fatalf("godotenv.Read() error = %v", err)
	}
	if parsed["KEEP"] != "old" {
		t.Fatalf("KEEP = %q, want old", parsed["KEEP"])
	}
	if parsed["CODEX_REFRESH_TOKEN"] != "rotated" {
		t.Fatalf("CODEX_REFRESH_TOKEN = %q, want rotated", parsed["CODEX_REFRESH_TOKEN"])
	}
	if parsed["CODEX_ACCESS_TOKEN"] != "fresh" {
		t.Fatalf("CODEX_ACCESS_TOKEN = %q, want fresh", parsed["CODEX_ACCESS_TOKEN"])
	}
	assertEnvMode(t, db.EnvFilePath)
}

func TestDb_UpdateEnvVars_MissingFile(t *testing.T) {
	dir := t.TempDir()
	db := NewDb(dir)

	if err := db.UpdateEnvVars(map[string]string{"CODEX_ACCESS_TOKEN": "fresh"}); err != nil {
		t.Fatalf("UpdateEnvVars() error = %v", err)
	}

	parsed, err := godotenv.Read(db.EnvFilePath)
	if err != nil {
		t.Fatalf("godotenv.Read() error = %v", err)
	}
	if parsed["CODEX_ACCESS_TOKEN"] != "fresh" {
		t.Fatalf("CODEX_ACCESS_TOKEN = %q, want fresh", parsed["CODEX_ACCESS_TOKEN"])
	}
	assertEnvMode(t, db.EnvFilePath)
}

func TestDb_UpdateEnvVars_CorruptFile(t *testing.T) {
	dir := t.TempDir()
	db := NewDb(dir)
	if err := os.Mkdir(db.EnvFilePath, 0700); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}

	err := db.UpdateEnvVars(map[string]string{"CODEX_ACCESS_TOKEN": "fresh"})
	if err == nil {
		t.Fatal("UpdateEnvVars() error = nil, want corrupt-file error")
	}
}

func TestDb_UpdateEnvVars_SkipEmpty(t *testing.T) {
	dir := t.TempDir()
	db := NewDb(dir)
	if err := db.SaveEnv("CODEX_REFRESH_TOKEN=live\nKEEP=old\n"); err != nil {
		t.Fatalf("SaveEnv() error = %v", err)
	}

	if err := db.UpdateEnvVars(map[string]string{
		"CODEX_REFRESH_TOKEN": "",
		"CODEX_ACCESS_TOKEN":  "fresh",
	}); err != nil {
		t.Fatalf("UpdateEnvVars() error = %v", err)
	}

	parsed, err := godotenv.Read(db.EnvFilePath)
	if err != nil {
		t.Fatalf("godotenv.Read() error = %v", err)
	}
	if parsed["CODEX_REFRESH_TOKEN"] != "live" {
		t.Fatalf("CODEX_REFRESH_TOKEN = %q, want live", parsed["CODEX_REFRESH_TOKEN"])
	}
	if parsed["CODEX_ACCESS_TOKEN"] != "fresh" {
		t.Fatalf("CODEX_ACCESS_TOKEN = %q, want fresh", parsed["CODEX_ACCESS_TOKEN"])
	}
	if parsed["KEEP"] != "old" {
		t.Fatalf("KEEP = %q, want old", parsed["KEEP"])
	}
}

func TestDb_UpdateEnvVars_Concurrent(t *testing.T) {
	dir := t.TempDir()
	db := NewDb(dir)
	if err := db.SaveEnv("KEEP=old\n"); err != nil {
		t.Fatalf("SaveEnv() error = %v", err)
	}

	var wg sync.WaitGroup
	errs := make(chan error, 2)
	wg.Add(2)
	go func() {
		defer wg.Done()
		errs <- db.UpdateEnvVars(map[string]string{"CODEX_ACCESS_TOKEN": "one"})
	}()
	go func() {
		defer wg.Done()
		errs <- db.UpdateEnvVars(map[string]string{"CODEX_REFRESH_TOKEN": "two"})
	}()
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("UpdateEnvVars() error = %v", err)
		}
	}

	parsed, err := godotenv.Read(db.EnvFilePath)
	if err != nil {
		t.Fatalf("godotenv.Read() error = %v", err)
	}
	if parsed["KEEP"] != "old" {
		t.Fatalf("KEEP = %q, want old", parsed["KEEP"])
	}
	if parsed["CODEX_ACCESS_TOKEN"] != "one" {
		t.Fatalf("CODEX_ACCESS_TOKEN = %q, want one", parsed["CODEX_ACCESS_TOKEN"])
	}
	if parsed["CODEX_REFRESH_TOKEN"] != "two" {
		t.Fatalf("CODEX_REFRESH_TOKEN = %q, want two", parsed["CODEX_REFRESH_TOKEN"])
	}
}

func assertEnvMode(t *testing.T, path string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		return
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat(%s) error = %v", path, err)
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Fatalf("%s mode = %o, want 0600", filepath.Base(path), perm)
	}
}

// writeFileAtomic gives the error of a failed create or rename, and it
// removes its temporary file.
func TestWriteFileAtomic_Errors(t *testing.T) {
	dir := t.TempDir()
	if err := writeFileAtomic(filepath.Join(dir, "missing", "f"), []byte("x"), 0600); err == nil {
		t.Error("create in a missing directory: no error")
	}

	// A rename onto a directory that is not empty fails.
	target := filepath.Join(dir, "target")
	if err := os.MkdirAll(filepath.Join(target, "child"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := writeFileAtomic(target, []byte("x"), 0600); err == nil {
		t.Error("rename onto a directory: no error")
	}
	if tmps, _ := filepath.Glob(filepath.Join(dir, ".tmp-*")); len(tmps) != 0 {
		t.Errorf("temporary files stay: %v", tmps)
	}
}

// TestDb_ConfigureMakesExistingSessionsAndContextsPrivate checks that
// Configure removes the group and other bits that earlier versions left on
// session and context folders and files, and never widens a mode.
func TestDb_ConfigureMakesExistingSessionsAndContextsPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no Unix file modes")
	}
	dir := t.TempDir()
	db := NewDb(dir)
	if err := os.WriteFile(db.EnvFilePath, []byte("KEY=VALUE\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"sessions", "contexts"} {
		folder := filepath.Join(dir, name)
		if err := os.Mkdir(folder, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(folder, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folder, "old.json"), []byte("[]"), 0644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(filepath.Join(folder, "old.json"), 0644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folder, "own.json"), []byte("[]"), 0400); err != nil {
			t.Fatal(err)
		}
	}

	if err := db.Configure(); err != nil {
		t.Fatalf("Configure() error = %v", err)
	}

	for _, name := range []string{"sessions", "contexts"} {
		folder := filepath.Join(dir, name)
		if got := filePerm(t, folder); got != 0o700 {
			t.Errorf("%s folder mode: got %v, want 0700", name, got)
		}
		if got := filePerm(t, filepath.Join(folder, "old.json")); got != 0o600 {
			t.Errorf("%s/old.json mode: got %v, want 0600", name, got)
		}
		if got := filePerm(t, filepath.Join(folder, "own.json")); got != 0o400 {
			t.Errorf("%s/own.json mode: got %v, want 0400 (never widened)", name, got)
		}
	}
}
