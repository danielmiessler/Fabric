package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/core"
	"github.com/danielmiessler/fabric/internal/plugins/db/fsdb"
)

// TestAttachmentKeepsInputHandling checks that the input text gets the same
// variables, {{input}} and raw mode handling with an attachment as without one.
func TestAttachmentKeepsInputHandling(t *testing.T) {
	db := fsdb.NewDb(t.TempDir())
	for name, content := range map[string]string{"plain": "PATTERN", "inline": "BEFORE {{input}} AFTER"} {
		dir := filepath.Join(db.Patterns.Dir, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "system.md"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	image := filepath.Join(t.TempDir(), "image.png")
	if err := os.WriteFile(image, []byte("\x89PNG\r\n\x1a\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		flags Flags
		want  []string // "role:text" for each message
	}{
		{"no pattern", Flags{Message: "IN"}, []string{"user:IN"}},
		{"plain pattern", Flags{Pattern: "plain", Message: "IN"}, []string{"system:PATTERN", "user:IN"}},
		{"inline pattern", Flags{Pattern: "inline", Message: "IN"}, []string{"user:BEFORE IN AFTER"}},
		{"raw", Flags{Pattern: "plain", Message: "IN", Raw: true}, []string{"user:PATTERN\nIN"}},
		{"input has variables", Flags{Message: "Hi {{name}}", InputHasVars: true, PatternVariables: map[string]string{"name": "Ann"}},
			[]string{"user:Hi Ann"}},
	}
	for _, tt := range tests {
		for _, attachments := range [][]string{nil, {image}} {
			name := tt.name
			if attachments != nil {
				name += " with attachment"
			}
			t.Run(name, func(t *testing.T) {
				flags := tt.flags
				flags.Attachments = attachments
				request, err := flags.BuildChatRequest("")
				if err != nil {
					t.Fatal(err)
				}
				session, err := core.NewChatter(db).BuildSession(request, flags.Raw, false)
				if err != nil {
					t.Fatal(err)
				}

				var got []string
				images := 0
				for _, message := range session.GetVendorMessages() {
					if _, err := message.MarshalJSON(); err != nil {
						t.Errorf("message cannot be saved in a session: %v", err)
					}
					text := message.Content
					for _, part := range message.MultiContent {
						if part.Type == chat.ChatMessagePartTypeImageURL {
							images++
						} else {
							text += part.Text
						}
					}
					got = append(got, message.Role+":"+text)
				}
				if strings.Join(got, "|") != strings.Join(tt.want, "|") {
					t.Errorf("messages = %q, want %q", got, tt.want)
				}
				if images != len(attachments) {
					t.Errorf("images = %d, want %d", images, len(attachments))
				}
			})
		}
	}
}
