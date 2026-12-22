package fsdb

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/joho/godotenv"
)

func NewDb(dir string) (db *Db) {

	db = &Db{Dir: dir}

	db.EnvFilePath = db.FilePath(".env")

	db.Patterns = &PatternsEntity{
		StorageEntity:          &StorageEntity{Label: "Patterns", Dir: db.FilePath("patterns"), ItemIsDir: true},
		SystemPatternFile:      "system.md",
		UniquePatternsFilePath: db.FilePath("unique_patterns.txt"),
		CustomPatternsDir:      "", // Configure sets this after it loads the .env file.
	}

	db.Sessions = &SessionsEntity{
		StorageEntity: &StorageEntity{Label: "Sessions", Dir: db.FilePath("sessions"), FileExtension: ".json"}}

	db.Contexts = &ContextsEntity{
		&StorageEntity{Label: "Contexts", Dir: db.FilePath("contexts")}}

	return
}

type Db struct {
	Dir string

	Patterns *PatternsEntity
	Sessions *SessionsEntity
	Contexts *ContextsEntity

	EnvFilePath string

	envMu sync.Mutex
}

func (o *Db) Configure() (err error) {
	if err = os.MkdirAll(o.Dir, 0700); err != nil {
		return
	}

	if err = o.LoadEnvFile(); err != nil {
		return
	}

	customPatternsDir := os.Getenv("CUSTOM_PATTERNS_DIRECTORY")
	if customPatternsDir != "" {
		if strings.HasPrefix(customPatternsDir, "~/") {
			if homeDir, err := os.UserHomeDir(); err == nil {
				customPatternsDir = filepath.Join(homeDir, customPatternsDir[2:])
			}
		}
		o.Patterns.CustomPatternsDir = customPatternsDir
	}

	if err = o.Patterns.Configure(); err != nil {
		return
	}

	if err = o.Sessions.Configure(); err != nil {
		return
	}

	if err = o.Contexts.Configure(); err != nil {
		return
	}

	// Sessions and contexts hold private text, also those that earlier
	// versions saved with 0644.
	if err = o.Sessions.MakePrivate(); err != nil {
		return
	}
	if err = o.Contexts.MakePrivate(); err != nil {
		return
	}

	return
}

func (o *Db) LoadEnvFile() (err error) {
	if err = godotenv.Load(o.EnvFilePath); err != nil {
		err = fmt.Errorf(i18n.T("db_error_loading_env_file"), err)
	}
	return
}

func (o *Db) IsEnvFileExists() (ret bool) {
	_, err := os.Stat(o.EnvFilePath)
	ret = !os.IsNotExist(err)
	return
}

// SaveEnv writes the settings in content, one NAME=value line for each, to the
// .env file. The other entries and the comments in the file stay as they are,
// for example FABRIC_API_KEY or the key of a vendor that is not configured now.
func (o *Db) SaveEnv(content string) error {
	return o.WithEnvLock(func() error {
		current, err := os.ReadFile(o.EnvFilePath)
		if err != nil && !os.IsNotExist(err) {
			return fmt.Errorf(i18n.T("db_error_loading_env_file"), err)
		}
		merged, err := mergeEnv(string(current), content)
		if err != nil {
			return fmt.Errorf(i18n.T("db_error_loading_env_file"), err)
		}
		// A stray quote in a value would make the file unreadable, also for the
		// next save.
		if _, err := godotenv.Unmarshal(merged); err != nil {
			return fmt.Errorf(i18n.T("db_error_updating_env_file"), err)
		}
		if err := writeFileAtomic(o.EnvFilePath, []byte(merged), 0600); err != nil {
			return fmt.Errorf(i18n.T("db_error_updating_env_file"), err)
		}
		return nil
	})
}

// mergeEnv returns current, the text of an .env file, with the settings in
// content. Only the entry of a setting with a new value changes. A setting that
// current does not have goes to the top. A variable that is empty in the
// environment goes away, because a reset in the setup leaves it empty there.
func mergeEnv(current, content string) (string, error) {
	values, err := godotenv.Unmarshal(current)
	if err != nil {
		return "", err
	}

	changed := make(map[string]string) // The new line of a variable, or "" to remove it.
	for name, value := range values {
		if env, found := os.LookupEnv(name); found && env == "" && value != "" {
			changed[name] = ""
		}
	}
	var merged strings.Builder
	for line := range strings.Lines(content) {
		name, value, _ := strings.Cut(strings.TrimSuffix(line, "\n"), "=")
		old, found := values[name]
		switch {
		case !found:
			merged.WriteString(line)
		case old != value:
			changed[name] = line
		default:
			delete(changed, name)
		}
	}

	entry := ""
	for line := range strings.Lines(current) {
		entry += line
		variables, err := godotenv.Unmarshal(entry)
		if err != nil {
			continue // A quoted value can continue on the next line.
		}
		for name := range variables {
			if newLine, found := changed[name]; found {
				entry = newLine
				changed[name] = "" // Remove a second entry for the same variable.
			}
		}
		merged.WriteString(entry)
		entry = ""
	}
	return merged.String(), nil
}

func (o *Db) ReadEnvFile() (map[string]string, error) {
	env, err := godotenv.Read(o.EnvFilePath)
	if err != nil {
		if o.IsEnvFileExists() {
			return nil, fmt.Errorf(i18n.T("db_error_loading_env_file"), err)
		}
		return map[string]string{}, nil
	}
	return env, nil
}

func (o *Db) WithEnvLock(fn func() error) error {
	o.envMu.Lock()
	defer o.envMu.Unlock()

	lockFile, err := os.OpenFile(o.EnvFilePath+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return fmt.Errorf(i18n.T("db_error_updating_env_file"), err)
	}
	defer lockFile.Close()
	if err := lockExclusive(lockFile); err != nil {
		return fmt.Errorf(i18n.T("db_error_updating_env_file"), err)
	}
	defer unlockExclusive(lockFile)

	return fn()
}

// UpdateEnvVars merges non-empty values into .env under a file lock.
// Comments and key order are not preserved.
func (o *Db) UpdateEnvVars(updates map[string]string) error {
	return o.WithEnvLock(func() error {
		return o.ApplyEnvUpdates(updates)
	})
}

// ApplyEnvUpdates writes non-empty updates atomically. Callers holding WithEnvLock use this.
func (o *Db) ApplyEnvUpdates(updates map[string]string) error {
	env, err := o.ReadEnvFile()
	if err != nil {
		return err
	}
	for key, value := range updates {
		if strings.TrimSpace(value) == "" {
			continue
		}
		env[key] = value
	}
	if err := writeEnvFileAtomic(o.EnvFilePath, env); err != nil {
		return fmt.Errorf(i18n.T("db_error_updating_env_file"), err)
	}
	return nil
}

func writeEnvFileAtomic(path string, env map[string]string) error {
	content, err := godotenv.Marshal(env)
	if err != nil {
		return err
	}
	return writeFileAtomic(path, []byte(content+"\n"), 0600)
}

// writeFileAtomic writes content to a temporary file in the same directory
// and then renames it to path. A reader thus never sees a partial file. The
// file gets perm less the umask, as with os.WriteFile.
func writeFileAtomic(path string, content []byte, perm os.FileMode) error {
	tmp, err := os.OpenFile(filepath.Join(filepath.Dir(path), ".tmp-"+rand.Text()),
		os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	_, err = tmp.Write(content)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

func (o *Db) FilePath(fileName string) (ret string) {
	return filepath.Join(o.Dir, fileName)
}

type DirectoryChange struct {
	Dir       string
	Timestamp time.Time
}
