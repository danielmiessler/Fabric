package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/danielmiessler/fabric/internal/core"
	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/plugins/db/fsdb"
)

// The config folder and the .env file hold API keys, so only the owner can read them.
const ConfigDirPerms os.FileMode = 0700
const EnvFilePerms os.FileMode = 0600

func initializeFabric(searchOnly bool) (registry *core.PluginRegistry, err error) {
	var homedir string
	if homedir, err = os.UserHomeDir(); err != nil {
		return
	}

	fabricDb := fsdb.NewDb(filepath.Join(homedir, ".config/fabric"))
	// A search-only run can start on a fresh install, before .env exists.
	// Search does not use the patterns, sessions and contexts that Configure skips then.
	if err = fabricDb.Configure(); err != nil && !(searchOnly && !fabricDb.IsEnvFileExists()) {
		return
	}

	if registry, err = core.NewPluginRegistry(fabricDb); err != nil {
		return
	}

	return
}

// ensureEnvFile creates ~/.config/fabric/.env and its parent directory when the file does not exist.
func ensureEnvFile() (err error) {
	var homedir string
	if homedir, err = os.UserHomeDir(); err != nil {
		return fmt.Errorf("%s", fmt.Sprintf(i18n.T("could_not_determine_home_dir"), err))
	}
	configDir := filepath.Join(homedir, ".config", "fabric")
	envPath := filepath.Join(configDir, ".env")

	if _, statErr := os.Stat(envPath); statErr != nil {
		if !os.IsNotExist(statErr) {
			return fmt.Errorf("%s", fmt.Sprintf(i18n.T("could_not_stat_env_file"), statErr))
		}
		if err = os.MkdirAll(configDir, ConfigDirPerms); err != nil {
			return fmt.Errorf("%s", fmt.Sprintf(i18n.T("could_not_create_config_dir"), err))
		}
		if err = os.WriteFile(envPath, []byte{}, EnvFilePerms); err != nil {
			return fmt.Errorf("%s", fmt.Sprintf(i18n.T("could_not_create_env_file"), err))
		}
	}
	return
}
