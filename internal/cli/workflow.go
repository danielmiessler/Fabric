package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"strings"

	"github.com/danielmiessler/fabric/internal/i18n"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/core"
	"github.com/danielmiessler/fabric/internal/domain"
	debuglog "github.com/danielmiessler/fabric/internal/log"
	"github.com/danielmiessler/fabric/internal/plugins/db/fsdb"
	"github.com/danielmiessler/fabric/internal/util"
	"gopkg.in/yaml.v3"
)

// Workflow describes a simple sequential pattern composition.
// Each step's output becomes the next step's input.
type Workflow struct {
	Name  string         `yaml:"name,omitempty"`
	Steps []WorkflowStep `yaml:"steps"`
}

type WorkflowStep struct {
	Pattern   string            `yaml:"pattern"`
	Input     string            `yaml:"input,omitempty"`
	Variables map[string]string `yaml:"variables,omitempty"`
	Model     string            `yaml:"model,omitempty"`
	Vendor    string            `yaml:"vendor,omitempty"`
}

// patternResolver is the part of the patterns store that Validate needs.
type patternResolver interface {
	GetRaw(name string) (*fsdb.Pattern, error)
}

// stepLabel returns the "[step N/TOTAL pattern]" prefix. Every workflow log line
// and error starts with it, so one grep pattern finds them all.
func stepLabel(idx, total int, pattern string) string {
	return fmt.Sprintf(i18n.T("workflow_step_label"), idx+1, total, pattern)
}

// LoadWorkflow parses a workflow definition from a YAML or JSON file (JSON is
// valid YAML). It does not validate the contents – call Validate before running.
func LoadWorkflow(path string) (wf *Workflow, err error) {
	absPath, err := util.GetAbsolutePath(path)
	if err != nil {
		return nil, fmt.Errorf(i18n.T("workflow_invalid_path"), err)
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, fmt.Errorf(i18n.T("workflow_read_failed"), err)
	}

	wf = &Workflow{}
	if err = yaml.Unmarshal(data, wf); err != nil {
		return nil, fmt.Errorf(i18n.T("workflow_parse_failed"), err)
	}
	return
}

// Validate performs all pre-flight checks on a workflow:
//   - at least one step is defined
//   - every step has a non-empty pattern name
//   - no pattern appears twice in a row (accidental duplication)
//   - every named pattern resolves against the patterns store (unless the
//     name looks like a file path, which is resolved lazily at run time)
//
// Passing nil for patterns skips the existence check – useful for unit tests
// that don't have a configured fsdb.
func (wf *Workflow) Validate(patterns patternResolver) error {
	if len(wf.Steps) == 0 {
		return errors.New(i18n.T("workflow_no_steps"))
	}

	var prev string
	total := len(wf.Steps)
	for i, step := range wf.Steps {
		name := strings.TrimSpace(step.Pattern)
		label := stepLabel(i, total, name)

		if name == "" {
			return fmt.Errorf(i18n.T("workflow_missing_pattern"), stepLabel(i, total, "?"))
		}
		if name == prev {
			return fmt.Errorf(i18n.T("workflow_repeats_previous_step"), label)
		}
		prev = name

		if patterns != nil && !fsdb.LooksLikePatternFilePath(name) {
			if _, err := patterns.GetRaw(name); err != nil {
				return fmt.Errorf(i18n.T("workflow_pattern_not_found"), label, err)
			}
		}
	}
	return nil
}

// runWorkflow runs the steps in order. Each output becomes the next input.
// It returns the last output. The caller prints it.
func runWorkflow(
	registry *core.PluginRegistry,
	wf *Workflow,
	input string,
	flags *Flags,
	chatOptions *domain.ChatOptions,
) (result string, err error) {
	language := flags.Language
	if language == "" {
		language = registry.Language.DefaultLanguage.Value
	}
	meta := strings.Join(os.Args[1:], " ")

	total := len(wf.Steps)
	for i, step := range wf.Steps {
		isLast := i == total-1
		label := stepLabel(i, total, step.Pattern)
		stepErr := func(e error) error {
			if _, ok := errors.AsType[*domain.ProviderError](e); ok {
				return fmt.Errorf(i18n.T("workflow_step_provider_error"), label)
			}
			return fmt.Errorf(i18n.T("workflow_step_failed"), label, e)
		}

		stepInput, usedOverride := resolveStepInputWithOverride(step, input)
		if usedOverride {
			fmt.Fprintf(os.Stderr, "%s using custom input (%d chars)\n", label, len(stepInput))
		}

		// Progress goes to stderr so stdout holds only the result.
		fmt.Fprintf(os.Stderr, "%s running...\n", label)

		model, vendor := resolveStepModel(step, flags)

		// Only the last step streams. Earlier steps return their output whole.
		stream := flags.Stream && isLast

		var chatter *core.Chatter
		if chatter, err = registry.GetChatter(model, flags.ModelContextLength,
			vendor, stream, flags.DryRun); err != nil {
			return "", stepErr(err)
		}

		// With --input-has-vars, replace the variables only in text from the
		// user: the first step input and each input in the workflow file. The
		// output of a step goes to the next step as literal text.
		stepInputHasVars := flags.InputHasVars && (i == 0 || usedOverride)

		req := &domain.ChatRequest{
			ContextName:           flags.Context,
			PatternName:           step.Pattern,
			PatternVariables:      mergeVars(flags.PatternVariables, step.Variables),
			InputHasVars:          stepInputHasVars,
			NoVariableReplacement: flags.NoVariableReplacement,
			StrategyName:          flags.Strategy,
			Language:              language,
			Meta:                  meta,
		}
		if stepInput != "" {
			req.Message = &chat.ChatCompletionMessage{
				Role:    chat.ChatMessageRoleUser,
				Content: stepInput,
			}
		}

		// The attachments belong to the input of the run, so only the first step gets them.
		if i == 0 && len(flags.Attachments) > 0 {
			if req.Message == nil {
				req.Message = &chat.ChatCompletionMessage{Role: chat.ChatMessageRoleUser}
			}
			if req.Message.MultiContent, err = flags.attachmentParts(); err != nil {
				return "", stepErr(err)
			}
		}

		// Copy the options so per-step changes do not leak into the next step.
		opts := *chatOptions
		opts.Model = model
		opts.Quiet = !isLast

		debuglog.Log("%s model=%s vendor=%s inputLen=%d override=%t\n",
			label, model, vendor, len(stepInput), usedOverride)

		var session *fsdb.Session
		if session, err = chatter.Send(context.Background(), req, &opts); err != nil {
			return "", stepErr(err)
		}

		out, extractErr := extractStepOutput(session, isLast && (flags.Extract || flags.ExtractLast))
		if extractErr != nil {
			return "", stepErr(extractErr)
		}

		fmt.Fprintf(os.Stderr, "%s done (%d chars)\n", label, len(out))

		result = out
		input = out // pipe into next step
	}
	return result, nil
}

// Keep the original indentation and trailing spaces for code extraction.
func extractStepOutput(session *fsdb.Session, preserveWhitespace bool) (string, error) {
	if session == nil {
		return "", errors.New(i18n.T("workflow_model_no_session"))
	}
	last := session.GetLastMessage()
	if last == nil {
		return "", errors.New(i18n.T("workflow_model_no_message"))
	}
	out := strings.TrimSpace(last.Content)
	if out == "" {
		return "", errors.New(i18n.T("workflow_model_empty_output"))
	}
	if preserveWhitespace {
		return last.Content, nil
	}
	return out, nil
}

// handleWorkflowProcessing loads, validates, and runs the workflow, then prints,
// copies, or writes the result.
func handleWorkflowProcessing(currentFlags *Flags, registry *core.PluginRegistry, messageTools string) (err error) {
	wf, err := LoadWorkflow(currentFlags.Workflow)
	if err != nil {
		return
	}

	if err = wf.Validate(registry.Db.Patterns); err != nil {
		return fmt.Errorf(i18n.T("workflow_invalid"), currentFlags.Workflow, err)
	}

	if messageTools != "" {
		currentFlags.AppendMessage(messageTools)
	}

	var chatOptions *domain.ChatOptions
	if chatOptions, err = currentFlags.BuildChatOptions(); err != nil {
		return
	}

	var result string
	if result, err = runWorkflow(registry, wf, currentFlags.Message, currentFlags, chatOptions); err != nil {
		return
	}

	result = currentFlags.selectOutput(result)

	// Print the result unless streaming already printed it. Remove terminal
	// control sequences from the displayed copy only.
	if !currentFlags.Stream || chatOptions.SuppressThink || chatOptions.BufferStream {
		if _, err = fmt.Println(domain.SanitizeTerminalOutput(strings.TrimSuffix(result, "\n"))); err != nil {
			return fmt.Errorf(i18n.T("workflow_stdout_write_failed"), err)
		}
	}

	if currentFlags.Copy {
		if err = CopyToClipboard(result); err != nil {
			return
		}
	}

	if currentFlags.Output != "" {
		err = CreateOutputFile(result, currentFlags.Output)
	}
	return
}

// resolveStepInputWithOverride returns the input for one step. A step.Input that
// is not blank after TrimSpace replaces carriedInput. Otherwise carriedInput stays.
func resolveStepInputWithOverride(step WorkflowStep, carriedInput string) (chosenInput string, usedOverride bool) {
	if override := strings.TrimSpace(step.Input); override != "" {
		return override, true
	}
	return carriedInput, false
}

// resolveStepModel returns the model and vendor for one step. The step fields
// come first, then -m and -V. A step without a model or a vendor also uses
// FABRIC_MODEL_<PATTERN> when -m is not set. A vendor in that value replaces -V.
func resolveStepModel(step WorkflowStep, flags *Flags) (model string, vendor string) {
	stepFlags := &Flags{
		Pattern: step.Pattern,
		Model:   cmp.Or(step.Model, flags.Model),
		Vendor:  cmp.Or(step.Vendor, flags.Vendor),
	}
	// The variable can name a model from a different vendor.
	if step.Vendor == "" {
		applyPatternModel(stepFlags)
	}
	return stepFlags.Model, stepFlags.Vendor
}

func mergeVars(base, override map[string]string) map[string]string {
	if len(base) == 0 && len(override) == 0 {
		return nil
	}
	out := maps.Clone(base)
	if out == nil {
		out = make(map[string]string, len(override))
	}
	maps.Copy(out, override)
	return out
}
