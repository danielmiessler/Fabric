package core

import (
	"os"
	"testing"

	"github.com/danielmiessler/fabric/internal/plugins/ai/openai"
	"github.com/danielmiessler/fabric/internal/plugins/db/fsdb"
	"github.com/joho/godotenv"
)

// SaveEnvFile runs after --setup, --updatepatterns and --changeDefaultModel. It keeps a variable
// that is not a Fabric setting, and the settings of a vendor that is not configured now.
func TestSaveEnvFile_KeepsOtherVariables(t *testing.T) {
	variables := map[string]string{
		"FABRIC_API_KEY":      "server-key",
		"OPENAI_API_KEY":      "sk-lan",
		"OPENAI_API_BASE_URL": "http://192.168.20.4:11440/v1", // Refused without FABRIC_ALLOW_INSECURE_LAN.
	}
	t.Setenv("FABRIC_ALLOW_INSECURE_LAN", "")
	for name, value := range variables {
		t.Setenv(name, value)
	}
	db := fsdb.NewDb(t.TempDir())
	if err := godotenv.Write(variables, db.EnvFilePath); err != nil {
		t.Fatalf("godotenv.Write() error = %v", err)
	}

	registry, err := NewPluginRegistry(db)
	if err != nil {
		t.Fatalf("NewPluginRegistry() error = %v", err)
	}
	if registry.VendorManager.FindByName("OpenAI") != nil {
		t.Fatal("OpenAI is configured, but the test needs a vendor that is not")
	}
	save := func() map[string]string {
		t.Helper()
		if err := registry.SaveEnvFile(); err != nil {
			t.Fatalf("SaveEnvFile() error = %v", err)
		}
		saved, err := godotenv.Read(db.EnvFilePath)
		if err != nil {
			t.Fatalf("godotenv.Read() error = %v", err)
		}
		return saved
	}

	saved := save()
	for name, want := range variables {
		if saved[name] != want {
			t.Errorf("%s = %q, want %q", name, saved[name], want)
		}
	}

	// A reset in the setup still removes the setting.
	client, ok := registry.VendorsAll.FindByName("OpenAI").(*openai.Client)
	if !ok {
		t.Fatal("expected OpenAI client in VendorsAll")
	}
	if err := client.ApiKey.OnAnswerWithReset("", true); err != nil {
		t.Fatalf("OnAnswerWithReset() error = %v", err)
	}
	if value, found := save()["OPENAI_API_KEY"]; found {
		t.Errorf("OPENAI_API_KEY = %q after a reset, want no entry", value)
	}
}

// These steps of the setup clear a setting that the user gave a new answer for.
func TestSaveEnvFile_RemovesClearedSettings(t *testing.T) {
	variables := map[string]string{
		"DEFAULT_VENDOR":      "Exolab",
		"DEFAULT_MODEL":       "llama-3.2-3b",
		"LANGUAGE_OUTPUT":     "de",
		"EXOLAB_API_BASE_URL": "http://localhost:52415",
		"EXOLAB_MODELS":       "llama-3.2-3b,qwen-2.5-7b",
	}
	tests := []struct {
		name    string
		answers string
		setup   func(*PluginRegistry) error
		cleared []string
	}{
		{"default model reset", "reset\n\n", func(r *PluginRegistry) error { return r.Defaults.Setup() }, []string{"DEFAULT_MODEL", "DEFAULT_VENDOR"}},
		{"unknown default model", "no-such-model\n\n", func(r *PluginRegistry) error { return r.Defaults.Setup() }, []string{"DEFAULT_VENDOR"}},
		{"unknown language", "english\n", func(r *PluginRegistry) error { return r.Language.Setup() }, []string{"LANGUAGE_OUTPUT"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for name, value := range variables {
				t.Setenv(name, value)
			}
			db := fsdb.NewDb(t.TempDir())
			if err := godotenv.Write(variables, db.EnvFilePath); err != nil {
				t.Fatalf("godotenv.Write() error = %v", err)
			}
			registry, err := NewPluginRegistry(db)
			if err != nil {
				t.Fatalf("NewPluginRegistry() error = %v", err)
			}
			stdin, w, err := os.Pipe()
			if err != nil {
				t.Fatalf("os.Pipe() error = %v", err)
			}
			_, _ = w.WriteString(tt.answers)
			_ = w.Close()
			oldStdin := os.Stdin
			os.Stdin = stdin
			t.Cleanup(func() { os.Stdin = oldStdin; _ = stdin.Close() })

			_ = tt.setup(registry) // An unknown model is an error, but the setup saves anyway.
			if err := registry.SaveEnvFile(); err != nil {
				t.Fatalf("SaveEnvFile() error = %v", err)
			}

			saved, err := godotenv.Read(db.EnvFilePath)
			if err != nil {
				t.Fatalf("godotenv.Read() error = %v", err)
			}
			for _, name := range tt.cleared {
				if value, found := saved[name]; found {
					t.Errorf("%s = %q, want no entry", name, value)
				}
			}
		})
	}
}
