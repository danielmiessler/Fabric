package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/core"
	"github.com/danielmiessler/fabric/internal/domain"
	debuglog "github.com/danielmiessler/fabric/internal/log"
	"github.com/danielmiessler/fabric/internal/plugins/ai/dryrun"
	"github.com/danielmiessler/fabric/internal/plugins/db/fsdb"
)

// fakePatterns implements patternResolver for validation tests.
type fakePatterns struct {
	known map[string]bool
}

func (f *fakePatterns) GetRaw(name string) (*fsdb.Pattern, error) {
	if f.known[name] {
		return &fsdb.Pattern{Name: name, Pattern: "# " + name}, nil
	}
	return nil, fmt.Errorf("pattern %q not found", name)
}

func TestLoadWorkflowYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wf.yaml")
	content := `name: demo
steps:
  - pattern: summarize
  - pattern: analyze_claims
    variables:
      role: expert
  - pattern: create_social_posts
    model: gpt-4o
`
	os.WriteFile(path, []byte(content), 0o644)

	wf, err := LoadWorkflow(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if wf.Name != "demo" || len(wf.Steps) != 3 {
		t.Fatalf("unexpected workflow: %+v", wf)
	}
	if wf.Steps[1].Variables["role"] != "expert" {
		t.Errorf("step 1 variables = %v", wf.Steps[1].Variables)
	}
	if wf.Steps[2].Model != "gpt-4o" {
		t.Errorf("step 2 model = %q", wf.Steps[2].Model)
	}
}

func TestLoadWorkflowJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wf.json")
	os.WriteFile(path, []byte(`{"steps":[{"pattern":"a"},{"pattern":"b"}]}`), 0o644)

	wf, err := LoadWorkflow(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(wf.Steps) != 2 || wf.Steps[1].Pattern != "b" {
		t.Fatalf("unexpected steps: %+v", wf.Steps)
	}
}

func TestLoadWorkflowBadPath(t *testing.T) {
	tests := []struct {
		name string
		path string
	}{
		{"absolute missing", "/definitely/does/not/exist.yaml"},
		{"relative missing", "./missing_workflow.yaml"},
		{"directory not file", t.TempDir()},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := LoadWorkflow(tc.path)
			if err == nil {
				t.Fatalf("expected error for %q, got nil", tc.path)
			}
			if !strings.Contains(err.Error(), "workflow") {
				t.Errorf("error %q should mention 'workflow'", err.Error())
			}
		})
	}
}

func TestLoadWorkflowMalformedYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")
	os.WriteFile(path, []byte("steps: [this is: not: valid"), 0o644)

	_, err := LoadWorkflow(path)
	if err == nil || !strings.Contains(err.Error(), "parsing workflow file") {
		t.Fatalf("expected YAML parse error, got %v", err)
	}
}

func TestValidate(t *testing.T) {
	store := &fakePatterns{known: map[string]bool{
		"summarize":  true,
		"improve_it": true,
	}}

	tests := []struct {
		name    string
		wf      *Workflow
		store   patternResolver
		wantErr string // substring that must appear in the error, "" = no error
	}{
		{
			name:  "happy path",
			wf:    &Workflow{Steps: []WorkflowStep{{Pattern: "summarize"}, {Pattern: "improve_it"}}},
			store: store,
		},
		{
			name:    "no steps",
			wf:      &Workflow{},
			store:   store,
			wantErr: "no steps",
		},
		{
			name:    "empty pattern",
			wf:      &Workflow{Steps: []WorkflowStep{{Pattern: "summarize"}, {Pattern: "  "}}},
			store:   store,
			wantErr: "[step 2/2 ?] missing required field 'pattern'",
		},
		{
			name:    "duplicate consecutive",
			wf:      &Workflow{Steps: []WorkflowStep{{Pattern: "summarize"}, {Pattern: "summarize"}}},
			store:   store,
			wantErr: "[step 2/2 summarize] repeats",
		},
		{
			name:    "unknown pattern",
			wf:      &Workflow{Steps: []WorkflowStep{{Pattern: "summarize"}, {Pattern: "does_not_exist"}}},
			store:   store,
			wantErr: "[step 2/2 does_not_exist] pattern not found",
		},
		{
			name:  "file path skips existence check",
			wf:    &Workflow{Steps: []WorkflowStep{{Pattern: "./local/prompt.md"}}},
			store: store,
		},
		{
			name: "nil store skips existence check",
			wf:   &Workflow{Steps: []WorkflowStep{{Pattern: "anything"}}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.wf.Validate(tc.store)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error %q does not contain %q", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestExtractStepOutput(t *testing.T) {
	ok := &fsdb.Session{}
	ok.Append(&chat.ChatCompletionMessage{Role: chat.ChatMessageRoleAssistant, Content: "  hello  "})

	blank := &fsdb.Session{}
	blank.Append(&chat.ChatCompletionMessage{Role: chat.ChatMessageRoleAssistant, Content: "   \n\t  "})

	tests := []struct {
		name    string
		sess    *fsdb.Session
		want    string
		wantErr string
	}{
		{"trims and returns content", ok, "hello", ""},
		{"nil session", nil, "", "no session"},
		{"empty session", &fsdb.Session{}, "", "no message"},
		{"whitespace only", blank, "", "empty output"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := extractStepOutput(tc.sess, false)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if out != tc.want {
					t.Fatalf("got %q, want %q", out, tc.want)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("got err=%v, want substring %q", err, tc.wantErr)
			}
		})
	}
}

func TestResolveStepInputWithOverride(t *testing.T) {
	carried := "previous step output"

	tests := []struct {
		name         string
		step         WorkflowStep
		wantInput    string
		wantOverride bool
	}{
		{
			name:      "no input field -> carried through",
			step:      WorkflowStep{Pattern: "p"},
			wantInput: carried,
		},
		{
			name:         "explicit input overrides carried",
			step:         WorkflowStep{Pattern: "p", Input: "  custom text  "},
			wantInput:    "custom text",
			wantOverride: true,
		},
		{
			name:      "whitespace-only input is NOT an override",
			step:      WorkflowStep{Pattern: "p", Input: "  \n\t  "},
			wantInput: carried,
		},
		{
			name:      "empty string is NOT an override",
			step:      WorkflowStep{Pattern: "p", Input: ""},
			wantInput: carried,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, overridden := resolveStepInputWithOverride(tc.step, carried)
			if got != tc.wantInput {
				t.Errorf("input = %q, want %q", got, tc.wantInput)
			}
			if overridden != tc.wantOverride {
				t.Errorf("overridden = %v, want %v", overridden, tc.wantOverride)
			}
		})
	}
}

func TestMergeVars(t *testing.T) {
	got := mergeVars(
		map[string]string{"a": "1", "b": "2"},
		map[string]string{"b": "override", "c": "3"},
	)
	if got["a"] != "1" || got["b"] != "override" || got["c"] != "3" {
		t.Errorf("unexpected merge result: %v", got)
	}
	if mergeVars(nil, nil) != nil {
		t.Error("expected nil for empty merge")
	}
}

// TestRunWorkflowInputHasVars checks that --input-has-vars replaces the
// variables in the user input and in a step input from the workflow file. The
// output of a step goes to the next step as literal text. Without the flag,
// each input stays as literal text.
func TestRunWorkflowInputHasVars(t *testing.T) {
	wf := &Workflow{Steps: []WorkflowStep{
		{Pattern: "first"},
		{Pattern: "second"},
		{Pattern: "third", Input: "{{name}} from the workflow file"},
	}}
	vendor := &stepVendor{Client: dryrun.NewClient(), reply: "{{name}} {{plugin:sys:env:HOME}}"}
	registry := newStepRegistry(t, vendor, wf)
	tests := []struct {
		inputHasVars bool
		want         []string
	}{
		{true, []string{"world from the user", "{{name}} {{plugin:sys:env:HOME}}", "world from the workflow file"}},
		{false, []string{"{{name}} from the user", "{{name}} {{plugin:sys:env:HOME}}", "{{name}} from the workflow file"}},
	}
	for _, tc := range tests {
		vendor.inputs = nil
		flags := &Flags{
			InputHasVars:     tc.inputHasVars,
			PatternVariables: map[string]string{"name": "world"},
			Language:         "en",
		}
		if _, err := runWorkflow(registry, wf, "{{name}} from the user", flags, &domain.ChatOptions{}); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(vendor.inputs, tc.want) {
			t.Errorf("InputHasVars=%t: step inputs = %q, want %q", tc.inputHasVars, vendor.inputs, tc.want)
		}
	}
}

func TestRunWorkflowPatternModel(t *testing.T) {
	// With an explicit vendor, the model must be in the DryRun model list.
	t.Setenv("FABRIC_MODEL_FIRST_STEP", "DryRun|dry-run-model")
	t.Setenv("FABRIC_MODEL_SECOND", "second-model")
	t.Setenv("FABRIC_MODEL_THIRD", "third-model")
	wf := &Workflow{Steps: []WorkflowStep{
		{Pattern: "first-step"},
		{Pattern: "second"},
		{Pattern: "third", Model: "step-model"},
		{Pattern: "third", Vendor: "DryRun"},
		{Pattern: "fourth"},
	}}
	tests := []struct {
		name  string
		model string
		want  []string
	}{
		{"without -m", "", []string{"dry-run-model", "second-model", "step-model", "test-model", "test-model"}},
		{"with -m", "dry-run-model", []string{"dry-run-model", "dry-run-model", "step-model", "dry-run-model", "dry-run-model"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			vendor := &stepVendor{Client: dryrun.NewClient(), reply: "reply"}
			registry := newStepRegistry(t, vendor, wf)
			flags := &Flags{Model: tc.model, Language: "en"}
			if _, err := runWorkflow(registry, wf, "input", flags, &domain.ChatOptions{}); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(vendor.models, tc.want) {
				t.Errorf("step models = %q, want %q", vendor.models, tc.want)
			}
		})
	}
}

func TestResolveStepModel(t *testing.T) {
	tests := []struct {
		name       string
		env        string
		step       WorkflowStep
		flags      Flags
		wantModel  string
		wantVendor string
	}{
		{"nothing set", "", WorkflowStep{}, Flags{}, "", ""},
		{"-V only", "", WorkflowStep{}, Flags{Vendor: "flag-vendor"}, "", "flag-vendor"},
		{"variable model keeps -V", "env-model", WorkflowStep{}, Flags{Vendor: "flag-vendor"}, "env-model", "flag-vendor"},
		{"variable vendor replaces -V", "env-vendor|env-model", WorkflowStep{}, Flags{Vendor: "flag-vendor"}, "env-model", "env-vendor"},
		{"-m ignores variable", "env-vendor|env-model", WorkflowStep{}, Flags{Model: "flag-model"}, "flag-model", ""},
		{"-m and -V ignore variable", "env-vendor|env-model", WorkflowStep{}, Flags{Model: "flag-model", Vendor: "flag-vendor"}, "flag-model", "flag-vendor"},
		{"step model ignores variable", "env-vendor|env-model", WorkflowStep{Model: "step-model"}, Flags{Vendor: "flag-vendor"}, "step-model", "flag-vendor"},
		{"step vendor ignores variable", "env-vendor|env-model", WorkflowStep{Vendor: "step-vendor"}, Flags{Vendor: "flag-vendor"}, "", "step-vendor"},
		{"step vendor keeps -m", "env-vendor|env-model", WorkflowStep{Vendor: "step-vendor"}, Flags{Model: "flag-model", Vendor: "flag-vendor"}, "flag-model", "step-vendor"},
		{"step replaces all", "env-vendor|env-model", WorkflowStep{Model: "step-model", Vendor: "step-vendor"}, Flags{Model: "flag-model", Vendor: "flag-vendor"}, "step-model", "step-vendor"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("FABRIC_MODEL_MY_STEP", tc.env)
			tc.step.Pattern = "my-step"
			model, vendor := resolveStepModel(tc.step, &tc.flags)
			if model != tc.wantModel || vendor != tc.wantVendor {
				t.Errorf("model, vendor = %q, %q, want %q, %q", model, vendor, tc.wantModel, tc.wantVendor)
			}
		})
	}
}

func TestRunWorkflowAttachments(t *testing.T) {
	// A local PNG keeps the test offline. Its header is enough for the MIME type.
	png := filepath.Join(t.TempDir(), "diagram.png")
	must(t, os.WriteFile(png, []byte("\x89PNG\r\n\x1a\n"), 0o644))
	const dataURL = "data:image/png;base64,iVBORw0KGgo="
	image := chat.ChatMessagePart{Type: chat.ChatMessagePartTypeImageURL, ImageURL: &chat.ChatMessageImageURL{URL: dataURL}}
	text := chat.ChatMessagePart{Type: chat.ChatMessagePartTypeText, Text: "describe"}
	wf := &Workflow{Steps: []WorkflowStep{{Pattern: "first"}, {Pattern: "second"}}}
	for _, tc := range []struct {
		input string
		want  []chat.ChatMessagePart
	}{
		{"describe", []chat.ChatMessagePart{text, image}},
		{"", []chat.ChatMessagePart{image}},
	} {
		vendor := &stepVendor{Client: dryrun.NewClient(), reply: "reply"}
		registry := newStepRegistry(t, vendor, wf)
		flags := &Flags{Attachments: []string{png}, Language: "en"}
		if _, err := runWorkflow(registry, wf, tc.input, flags, &domain.ChatOptions{}); err != nil {
			t.Fatal(err)
		}
		if len(vendor.parts) != 2 {
			t.Fatalf("input %q: got %d model calls, want 2", tc.input, len(vendor.parts))
		}
		if !reflect.DeepEqual(vendor.parts[0], tc.want) {
			t.Errorf("input %q: first step parts = %+v, want %+v", tc.input, vendor.parts[0], tc.want)
		}
		if len(vendor.parts[1]) != 0 {
			t.Errorf("input %q: second step parts = %+v, want none", tc.input, vendor.parts[1])
		}
	}

	flags := &Flags{Attachments: []string{filepath.Join(t.TempDir(), "missing.png")}, Language: "en"}
	vendor := &stepVendor{Client: dryrun.NewClient(), reply: "reply"}
	if _, err := runWorkflow(newStepRegistry(t, vendor, wf), wf, "describe", flags, &domain.ChatOptions{}); err == nil || len(vendor.inputs) != 0 {
		t.Errorf("missing attachment: error = %v after %d model calls, want an error before the first call", err, len(vendor.inputs))
	}
}

func newWorkflowTest(t *testing.T, vendor *stepVendor, flags *Flags) *core.PluginRegistry {
	t.Helper()
	dir := t.TempDir()
	wfPath := filepath.Join(dir, "wf.yaml")
	steps := "steps:\n  - pattern: first\n"
	if vendor.firstReply != "" {
		steps += "  - pattern: second\n"
	}
	must(t, os.WriteFile(wfPath, []byte(steps), 0o644))
	wf, err := LoadWorkflow(wfPath)
	must(t, err)

	flags.Workflow, flags.Message, flags.Language = wfPath, "in", "en"
	flags.Output = filepath.Join(dir, "out.txt")
	return newStepRegistry(t, vendor, wf)
}

func stubClipboard(t *testing.T, err error) *[]string {
	t.Helper()
	old := writeClipboard
	t.Cleanup(func() { writeClipboard = old })
	var copied []string
	writeClipboard = func(message string) error {
		copied = append(copied, message)
		return err
	}
	return &copied
}

// TestHandleWorkflowProcessingSanitizesOutput checks that the printed result
// has no terminal control sequence, and that the output file keeps the full
// reply.
func TestHandleWorkflowProcessingSanitizesOutput(t *testing.T) {
	const reply = "a\x1b]8;;http://evil.example\x07b"
	flags := &Flags{}
	registry := newWorkflowTest(t, &stepVendor{Client: dryrun.NewClient(), reply: reply}, flags)
	printed := captureStdout(t, func() { must(t, handleWorkflowProcessing(flags, registry, "")) })
	if got := string(printed); got != "ab\n" {
		t.Errorf("printed %q, want %q", got, "ab\n")
	}
	saved, err := os.ReadFile(flags.Output)
	must(t, err)
	if string(saved) != reply+"\n" {
		t.Errorf("output file = %q, want %q", saved, reply+"\n")
	}
}

func TestHandleWorkflowProcessingExtract(t *testing.T) {
	const blocks = "First:\n```go\nfmt.Println(1)\n```\nLast:\n```sh\necho 2\n```"
	const indented = "    ~~~\n    example\n    ~~~\nprivate prose\n```\nreal\n```"
	const plain = "  no block  \n"
	tests := []struct {
		name  string
		reply string
		flags Flags
		want  string
	}{
		{"extract", blocks, Flags{Extract: true}, "fmt.Println(1)"},
		{"extract with stream", blocks, Flags{Extract: true, Stream: true}, "fmt.Println(1)"},
		{"extract-last", blocks, Flags{ExtractLast: true}, "echo 2"},
		{"extract-last with stream", blocks, Flags{ExtractLast: true, Stream: true}, "echo 2"},
		{"live", "live reply", Flags{Stream: true}, "live reply"},
		{"suppress thoughts", "<think>\n~~~\nprivate\n~~~\n</think>\n" + blocks, Flags{Stream: true, SuppressThink: true, Extract: true}, "fmt.Println(1)"},
		{"both", blocks, Flags{Extract: true, ExtractLast: true}, "echo 2"},
		{"empty", "~~~\n~~~", Flags{Extract: true}, ""},
		{"indented", indented, Flags{Extract: true}, "real"},
		{"indented last", indented, Flags{ExtractLast: true, Stream: true}, "real"},
		{"plain", plain, Flags{Extract: true, Stream: true}, plain},
		{"plain last", plain, Flags{ExtractLast: true}, plain},
		{"unclosed", "~~~\ncode  ", Flags{Extract: true}, "code  "},
		{"unclosed last", "~~~\ncode  ", Flags{ExtractLast: true, Stream: true}, "code  "},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			flags := tc.flags
			flags.Copy = true
			copied := stubClipboard(t, nil)
			registry := newWorkflowTest(t, &stepVendor{Client: dryrun.NewClient(), reply: tc.reply}, &flags)
			printed := captureStdout(t, func() { must(t, handleWorkflowProcessing(&flags, registry, "")) })
			want := tc.want
			if !strings.HasSuffix(want, "\n") {
				want += "\n"
			}
			if string(printed) != want {
				t.Errorf("printed %q, want %q", printed, want)
			}
			if !slices.Equal(*copied, []string{tc.want}) {
				t.Errorf("copied %q, want %q", *copied, tc.want)
			}
			saved, err := os.ReadFile(flags.Output)
			must(t, err)
			if string(saved) != want {
				t.Errorf("output file = %q, want %q", saved, want)
			}
		})
	}
}

func TestWorkflowExtractFinalStep(t *testing.T) {
	const first = "intro\n~~~\nprevious\n~~~\nend"
	const code = "a\x1b]8;;http://evil.example\x07b"
	vendor := &stepVendor{Client: dryrun.NewClient(), firstReply: first, reply: "intro\n~~~\nother\n~~~\n~~~\n" + code + "\n~~~"}
	flags := &Flags{Stream: true, ExtractLast: true, Copy: true}
	registry := newWorkflowTest(t, vendor, flags)
	copied := stubClipboard(t, nil)
	printed := captureStdout(t, func() { must(t, handleWorkflowProcessing(flags, registry, "")) })
	if !slices.Equal(vendor.inputs, []string{"in", first}) {
		t.Errorf("step inputs = %q", vendor.inputs)
	}
	if string(printed) != "ab\n" {
		t.Errorf("printed %q, want ab followed by one newline", printed)
	}
	if !slices.Equal(*copied, []string{code}) {
		t.Errorf("copied %q, want %q", *copied, code)
	}
	saved, err := os.ReadFile(flags.Output)
	must(t, err)
	if string(saved) != code+"\n" {
		t.Errorf("saved %q, want %q", saved, code+"\n")
	}
}

func TestWorkflowStdoutError(t *testing.T) {
	flags := &Flags{Stream: true, Extract: true}
	registry := newWorkflowTest(t, &stepVendor{Client: dryrun.NewClient(), reply: "~~~\ncode\n~~~"}, flags)
	readOnly, err := os.Open(os.DevNull)
	must(t, err)
	defer readOnly.Close()
	old := os.Stdout
	os.Stdout = readOnly
	defer func() { os.Stdout = old }()
	if err := handleWorkflowProcessing(flags, registry, ""); err == nil || !strings.Contains(err.Error(), "stdout") {
		t.Fatalf("expected stdout error, got %v", err)
	}
}

func TestWorkflowOutputErrors(t *testing.T) {
	for _, dest := range []string{"clipboard", "file"} {
		t.Run(dest, func(t *testing.T) {
			flags := &Flags{Extract: true, Stream: true, Copy: dest == "clipboard"}
			registry := newWorkflowTest(t, &stepVendor{Client: dryrun.NewClient(), reply: "~~~\ncode\n~~~"}, flags)
			copied := stubClipboard(t, fmt.Errorf("clipboard unavailable"))
			if !flags.Copy {
				must(t, os.WriteFile(flags.Output, []byte("original"), 0o600))
			}
			captureStdout(t, func() {
				if err := handleWorkflowProcessing(flags, registry, ""); err == nil {
					t.Fatal("expected output error")
				}
			})
			data, err := os.ReadFile(flags.Output)
			if flags.Copy {
				if !slices.Equal(*copied, []string{"code"}) || !os.IsNotExist(err) {
					t.Fatalf("clipboard = %q, file error = %v", *copied, err)
				}
			} else if err != nil || string(data) != "original" {
				t.Fatalf("original file changed: %q, %v", data, err)
			}
		})
	}
}

func captureWorkflowDiagnostics(t *testing.T, level debuglog.Level) *os.File {
	t.Helper()
	log, err := os.CreateTemp(t.TempDir(), "stderr")
	must(t, err)
	old, oldLevel := os.Stderr, debuglog.GetLevel()
	os.Stderr = log
	debuglog.SetOutput(log)
	debuglog.SetLevel(level)
	t.Cleanup(func() {
		debuglog.SetLevel(oldLevel)
		debuglog.SetOutput(old)
		os.Stderr = old
		log.Close()
	})
	return log
}

func TestWorkflowProviderError(t *testing.T) {
	const token = "private-token-123"
	for _, stream := range []bool{false, true} {
		t.Run(fmt.Sprintf("stream=%t", stream), func(t *testing.T) {
			log := captureWorkflowDiagnostics(t, debuglog.Wire)
			flags := &Flags{Stream: stream, Extract: true, Copy: true}
			vendor := &stepVendor{Client: dryrun.NewClient(), reply: "~~~\npartial", providerErr: errors.New(token)}
			registry := newWorkflowTest(t, vendor, flags)
			copied := stubClipboard(t, nil)
			var err error
			printed := captureStdout(t, func() { err = handleWorkflowProcessing(flags, registry, "") })
			if err == nil || !strings.Contains(err.Error(), "[step 1/1 first]") || strings.Contains(err.Error(), token) {
				t.Errorf("unexpected step error: %v", err)
			}
			data, err := os.ReadFile(log.Name())
			must(t, err)
			if strings.Contains(string(data), token) {
				t.Error("provider token in diagnostics")
			}
			if _, err := os.Stat(flags.Output); !os.IsNotExist(err) || len(printed) != 0 || len(*copied) != 0 {
				t.Error("workflow delivered a partial reply")
			}
		})
	}
}

func TestWorkflowDiagnostics(t *testing.T) {
	for level := debuglog.Off; level <= debuglog.Wire; level++ {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("level=%d/stream=%t", level, stream), func(t *testing.T) {
				log := captureWorkflowDiagnostics(t, level)
				flags := &Flags{Stream: stream, Extract: true}
				vendor := &stepVendor{Client: dryrun.NewClient(), reply: "private prose\n~~~\nprivate code\n~~~"}
				registry := newWorkflowTest(t, vendor, flags)
				flags.Message = "private prompt"
				captureStdout(t, func() { must(t, handleWorkflowProcessing(flags, registry, "")) })
				data, err := os.ReadFile(log.Name())
				must(t, err)
				for _, secret := range []string{flags.Message, "private prose", "private code", flags.Output, "content="} {
					if strings.Contains(string(data), secret) {
						t.Errorf("diagnostics contain %q", secret)
					}
				}
			})
		}
	}
}
