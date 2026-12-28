package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"testing"

	"github.com/danielmiessler/fabric/internal/i18n"
)

// TG12: the help text of --tui follows the chosen language.
func TestHelpTranslatesTUIDescription(t *testing.T) {
	if _, err := i18n.Init("de"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = i18n.Init("en") })

	got := (&TranslatedHelpWriter{}).getTranslatedDescription("tui")
	if want := i18n.T("open_terminal_ui"); got != want {
		t.Errorf("description = %q, want %q", got, want)
	}
	if got == "Open the interactive terminal UI" {
		t.Errorf("description is the English text in German: %q", got)
	}
}

// TG12: every long flag appears in each completion file, so a new flag
// cannot be missing from one shell.
func TestCompletionsListEveryLongFlag(t *testing.T) {
	formats := map[string]string{
		"fabric.bash": "--%s",
		"_fabric":     "--%s",
		"fabric.fish": "-l %s",
	}
	flagType := reflect.TypeFor[Flags]()
	for field := range flagType.Fields() {
		long := field.Tag.Get("long")
		if long == "" {
			continue
		}
		for file, format := range formats {
			data, err := os.ReadFile(filepath.Join("..", "..", "completions", file))
			if err != nil {
				t.Fatal(err)
			}
			pattern := regexp.MustCompile(regexp.QuoteMeta(fmt.Sprintf(format, long)) + `([^\w-]|$)`)
			if !pattern.Match(data) {
				t.Errorf("%s has no entry for --%s", file, long)
			}
		}
	}
}
