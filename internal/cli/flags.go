package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/danielmiessler/fabric/internal/i18n"
	debuglog "github.com/danielmiessler/fabric/internal/log"
	"github.com/danielmiessler/fabric/internal/util"
	"github.com/jessevdk/go-flags"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v3"
)

// Flags holds the parsed command-line flags. Cli passes them to the chat handlers.
// The defaults in the struct tags must match the domain.Default* constants.

type Flags struct {
	Pattern                         string               `short:"p" long:"pattern" yaml:"pattern" description:"Choose a pattern from the available patterns" default:""`
	Workflow                        string               `long:"workflow" description:"Run a sequence of patterns defined in a YAML or JSON workflow file" default:""`
	PatternVariables                map[string]string    `short:"v" long:"variable" description:"Values for pattern variables, e.g. -v=#role:expert -v=#points:30"`
	Context                         string               `short:"C" long:"context" description:"Choose a context from the available contexts" default:""`
	Session                         string               `long:"session" description:"Choose a session from the available sessions"`
	Attachments                     []string             `short:"a" long:"attachment" description:"Attachment path or URL (e.g. for OpenAI image recognition messages)"`
	Setup                           bool                 `short:"S" long:"setup" description:"Run setup for all reconfigurable parts of fabric"`
	Temperature                     float64              `short:"t" long:"temperature" yaml:"temperature" description:"Set temperature" default:"0.7"`
	TopP                            float64              `short:"T" long:"topp" yaml:"topp" description:"Set top P" default:"0.9"`
	Stream                          bool                 `short:"s" long:"stream" yaml:"stream" description:"Stream"`
	PresencePenalty                 float64              `short:"P" long:"presencepenalty" yaml:"presencepenalty" description:"Set presence penalty" default:"0.0"`
	Raw                             bool                 `short:"r" long:"raw" yaml:"raw" description:"Use the defaults of the model without sending chat options (temperature, top_p, etc.). Only affects OpenAI-compatible providers. Anthropic models always use smart parameter selection to comply with model-specific requirements."`
	FrequencyPenalty                float64              `short:"F" long:"frequencypenalty" yaml:"frequencypenalty" description:"Set frequency penalty" default:"0.0"`
	ListPatterns                    bool                 `short:"l" long:"listpatterns" description:"List all patterns"`
	ReadPattern                     string               `long:"readpattern" description:"Print the contents of the named pattern to the terminal"`
	ListAllModels                   bool                 `short:"L" long:"listmodels" description:"List all available models"`
	ListAllContexts                 bool                 `short:"x" long:"listcontexts" description:"List all contexts"`
	ListAllSessions                 bool                 `short:"X" long:"listsessions" description:"List all sessions"`
	UpdatePatterns                  bool                 `short:"U" long:"updatepatterns" description:"Update patterns"`
	Message                         string               `hidden:"true" description:"Messages to send to chat"`
	Copy                            bool                 `short:"c" long:"copy" description:"Copy to clipboard"`
	Model                           string               `short:"m" long:"model" yaml:"model" description:"Choose model"`
	Vendor                          string               `short:"V" long:"vendor" yaml:"vendor" description:"Specify vendor for the selected model (e.g., -V \"LM Studio\" -m openai/gpt-oss-20b)"`
	ModelContextLength              int                  `long:"modelContextLength" yaml:"modelContextLength" description:"Model context length (only affects ollama)"`
	MaxTokens                       int                  `long:"maxTokens" yaml:"maxTokens" description:"Maximum tokens the model may generate, including reasoning/thinking tokens (0 = vendor default)"`
	Output                          string               `short:"o" long:"output" description:"Output to file" default:""`
	OutputSession                   bool                 `long:"output-session" description:"Output the entire session (also a temporary one) to the output file"`
	Extract                         bool                 `long:"extract" description:"Output only the first fenced code block from the response (full response if none is found)"`
	ExtractLast                     bool                 `long:"extract-last" description:"Output only the last fenced code block from the response (full response if none is found)"`
	LatestPatterns                  string               `short:"n" long:"latest" description:"Number of latest patterns to list" default:"0"`
	ChangeDefaultModel              bool                 `short:"d" long:"changeDefaultModel" description:"Change default model"`
	YouTube                         string               `short:"y" long:"youtube" description:"YouTube video or play list \"URL\" to grab transcript, comments from it and send to chat or print it put to the console and store it in the output file"`
	YouTubePlaylist                 bool                 `long:"playlist" description:"Prefer playlist over video if both ids are present in the URL"`
	YouTubePlaylistSkipErrors       bool                 `long:"playlist-skip-errors" description:"Skip failed videos in a YouTube playlist and report them on stderr"`
	YouTubeTranscript               bool                 `long:"transcript" description:"Grab transcript from YouTube video and send to chat (it is used per default)."`
	YouTubeTranscriptWithTimestamps bool                 `long:"transcript-with-timestamps" description:"Grab transcript from YouTube video with timestamps and send to chat"`
	YouTubeVisual                   bool                 `long:"visual" description:"Extract visual data from video using OCR and FFmpeg"`
	YouTubeVisualSensitivity        float64              `long:"visual-sensitivity" description:"Tolerance for FFmpeg scene detection (0.0 - 1.0)" default:"0.4"`
	YouTubeVisualFps                int                  `long:"visual-fps" description:"Extract a specific number of frames per second instead of using scene detection" default:"0"`
	YouTubeComments                 bool                 `long:"comments" description:"Grab comments from YouTube video and send to chat"`
	YouTubeMetadata                 bool                 `long:"metadata" description:"Output video metadata"`
	YtDlpArgs                       string               `long:"yt-dlp-args" yaml:"ytDlpArgs" description:"Additional arguments to pass to yt-dlp (e.g. '--cookies-from-browser brave')"`
	Spotify                         string               `long:"spotify" description:"Spotify podcast or episode URL to grab metadata from and send to chat"`
	Language                        string               `short:"g" long:"language" description:"Specify the Language Code for the chat, e.g. -g=en -g=zh" default:""`
	ScrapeURL                       string               `short:"u" long:"scrape_url" description:"Scrape website URL to markdown using Jina AI"`
	ScrapeQuestion                  string               `short:"q" long:"scrape_question" description:"Search question using Jina AI"`
	RenderHTML                      string               `long:"render-html" description:"Render a local HTML file to Markdown with Blood Browser"`
	SerplySearch                    string               `long:"serply_search" description:"Search Google using Serply and send the results to chat"`
	ParallelSearch                  string               `long:"parallel_search" description:"Search the web using Parallel (anonymous by default) and return source excerpts"`
	FirecrawlSearch                 string               `long:"firecrawl_search" description:"Search the web using Firecrawl and send the top pages to chat as Markdown"`
	SearchApiSearch                 string               `long:"searchapi_search" description:"Search Google using SearchApi and send the results to chat"`
	SerpApiSearch                   string               `long:"serpapi_search" description:"Search the web using SerpApi and return titles, links and snippets"`
	SofyaSearch                     string               `long:"sofya_search" description:"Search the web using Sofya and send the top pages to chat as Markdown"`
	SpecStreamSearch                string               `long:"specstream_search" description:"Search the web using SpecStream and send the top results with page passages to chat"`
	ContextDevSearch                string               `long:"contextdev_search" description:"Search the web using Context.dev and return relevant passages"`
	TinyFishSearch                  string               `long:"tinyfish_search" description:"Search the web using TinyFish and send the top results to chat"`
	PerplexitySearch                string               `long:"perplexity_search" description:"Search with Perplexity and print the results or send them to chat"`
	ExaSearch                       string               `long:"exa_search" description:"Search the web using Exa and return relevant passages"`
	OlostepSearch                   string               `long:"olostep_search" description:"Search the web using Olostep and send the top pages to chat as Markdown"`
	KeenableSearch                  string               `long:"keenable_search" description:"Search the web using Keenable (no API key required) and send the results to chat"`
	Seed                            int                  `short:"e" long:"seed" yaml:"seed" description:"Seed to be used for LMM generation"`
	WipeContext                     string               `short:"w" long:"wipecontext" description:"Wipe context"`
	WipeSession                     string               `short:"W" long:"wipesession" description:"Wipe session"`
	PrintContext                    string               `long:"printcontext" description:"Print context"`
	PrintSession                    string               `long:"printsession" description:"Print session"`
	PrintPrompt                     bool                 `long:"print-prompt" description:"Print the rendered prompt without sending it to a model"`
	HtmlReadability                 bool                 `long:"readability" description:"Convert HTML input into a clean, readable view"`
	InputHasVars                    bool                 `long:"input-has-vars" description:"Apply variables to user input"`
	NoVariableReplacement           bool                 `long:"no-variable-replacement" description:"Disable pattern variable replacement"`
	DryRun                          bool                 `long:"dry-run" description:"Show what would be sent to the model without actually sending it"`
	Serve                           bool                 `long:"serve" description:"Serve the Fabric Rest API"`
	ServeOllama                     bool                 `long:"serveOllama" description:"Serve the Fabric Rest API with ollama endpoints"`
	TUI                             bool                 `long:"tui" description:"Open the interactive terminal UI"`
	ServeAddress                    string               `long:"address" description:"The address to bind the REST API" default:"127.0.0.1:8080"`
	ServeAPIKey                     string               `long:"api-key" env:"FABRIC_API_KEY" description:"API key used to secure server routes" default:""`
	ServeCORSOrigins                []string             `long:"cors-origins" env:"FABRIC_CORS_ORIGINS" env-delim:"," description:"Browser origins that can call the server (repeatable; * for all)"`
	Config                          string               `long:"config" description:"Path to YAML config file"`
	Version                         bool                 `long:"version" description:"Print current version"`
	ListExtensions                  bool                 `long:"listextensions" description:"List all registered extensions"`
	AddExtension                    string               `long:"addextension" description:"Register a new extension from config file path"`
	RemoveExtension                 string               `long:"rmextension" description:"Remove a registered extension by name"`
	Strategy                        string               `long:"strategy" description:"Choose a strategy from the available strategies" default:""`
	ListStrategies                  bool                 `long:"liststrategies" description:"List all strategies"`
	ListVendors                     bool                 `long:"listvendors" description:"List all vendors"`
	ShellCompleteOutput             bool                 `long:"shell-complete-list" description:"Output raw list without headers/formatting (for shell completion)"`
	Search                          bool                 `long:"search" description:"Enable web search tool for supported models (Anthropic, OpenAI, Gemini, Grok)"`
	SearchLocation                  string               `long:"search-location" description:"Set location for web search results (e.g., 'America/Los_Angeles')"`
	ImageFile                       string               `long:"image-file" description:"Save generated image to specified file path (e.g., 'output.png')"`
	ImageSize                       string               `long:"image-size" description:"Image dimensions: 1024x1024, 1536x1024, 1024x1536, auto (default: auto)"`
	ImageQuality                    string               `long:"image-quality" description:"Image quality: low, medium, high, auto (default: auto)"`
	ImageCompression                int                  `long:"image-compression" description:"Compression level 0-100 for JPEG/WebP formats (default: not set)"`
	ImageBackground                 string               `long:"image-background" description:"Background type: opaque, transparent (default: opaque, only for PNG/WebP)"`
	SuppressThink                   bool                 `long:"suppress-think" yaml:"suppressThink" description:"Suppress text enclosed in thinking tags"`
	ThinkStartTag                   string               `long:"think-start-tag" yaml:"thinkStartTag" description:"Start tag for thinking sections" default:"<think>"`
	ThinkEndTag                     string               `long:"think-end-tag" yaml:"thinkEndTag" description:"End tag for thinking sections" default:"</think>"`
	DisableResponsesAPI             bool                 `long:"disable-responses-api" yaml:"disableResponsesAPI" description:"Disable OpenAI Responses API (default: false)"`
	TranscribeFile                  string               `long:"transcribe-file" yaml:"transcribeFile" description:"Audio or video file to transcribe"`
	TranscribeModel                 string               `long:"transcribe-model" yaml:"transcribeModel" description:"Model to use for transcription (separate from chat model)"`
	SplitMediaFile                  bool                 `long:"split-media-file" yaml:"splitMediaFile" description:"Split audio/video files larger than 25MB using ffmpeg"`
	Voice                           string               `long:"voice" yaml:"voice" description:"TTS voice name for supported models (e.g., Kore, Charon, Puck)" default:"Kore"`
	ListGeminiVoices                bool                 `long:"list-gemini-voices" description:"List all available Gemini TTS voices"`
	ListTranscriptionModels         bool                 `long:"list-transcription-models" description:"List all available transcription models"`
	Notification                    bool                 `long:"notification" yaml:"notification" description:"Send desktop notification when command completes"`
	NotificationCommand             string               `long:"notification-command" yaml:"notificationCommand" description:"Custom command to run for notifications (overrides built-in notifications)"`
	Thinking                        domain.ThinkingLevel `long:"thinking" yaml:"thinking" description:"Set reasoning/thinking level (e.g., off, low, medium, high, or numeric tokens for Anthropic or Google Gemini)"`
	ShowMetadata                    bool                 `long:"show-metadata" description:"Print metadata (input/output tokens) to stderr"`
	Debug                           int                  `long:"debug" description:"Set debug level (0=off, 1=basic, 2=detailed, 3=trace, 4=wire)" default:"0"`
	patternFromBinary               bool                 // Init sets this when the pattern name comes from the binary name.
}

// These binary names do not select a pattern. "main" is argv[0] for
// "go run cmd/fabric/main.go". "cmd" is argv[0] in the tests.
var execNamesWithoutPattern = []string{"", "fabric", "fabric-ai", "main", "cmd"}

// Init Initialize flags. returns a Flags struct and an error
func Init() (ret *Flags, err error) {
	debuglog.SetLevel(debuglog.LevelFromInt(parseDebugLevel(os.Args[1:])))

	ret = &Flags{}
	parser := flags.NewParser(ret, flags.HelpFlag|flags.PassDoubleDash)

	var args []string
	if args, err = parser.Parse(); err != nil {
		if flagsErr, ok := err.(*flags.Error); ok && flagsErr.Type == flags.ErrHelp {
			CustomHelpHandler(parser, os.Stdout)
			os.Exit(0)
		}
		return
	}

	if opt := parser.FindOptionByLongName("render-html"); opt.IsSet() && !opt.IsSetDefault() {
		if strings.TrimSpace(ret.RenderHTML) == "" || len(args) != 0 {
			return nil, errors.New("--render-html requires one local HTML file")
		}
		for _, group := range parser.Groups() {
			for _, opt := range group.Options() {
				if opt.IsSet() && !opt.IsSetDefault() && opt.LongName != "render-html" && opt.LongName != "output" {
					return nil, fmt.Errorf("--render-html cannot be combined with --%s; only --output is supported", opt.LongName)
				}
			}
		}
		return ret, nil
	}

	// usedFlags records which YAML-backed flags the command line set. YAML must not override them.
	// The parser knows every flag syntax, such as "-sp name", "-t0.2" or "/t 0.2" on Windows.
	usedFlags := make(map[string]bool)
	for _, group := range parser.Groups() {
		for _, opt := range group.Options() {
			if opt.IsSet() && !opt.IsSetDefault() {
				if yamlTag := opt.Field().Tag.Get("yaml"); yamlTag != "" {
					usedFlags[yamlTag] = true
					debuglog.Debug(debuglog.Detailed, "CLI flag used: %s (yaml: %s)\n", opt, yamlTag)
				}
			}
		}
	}

	if ret.Pattern == "" {
		execName := filepath.Base(os.Args[0])
		execName = strings.TrimSuffix(execName, filepath.Ext(execName))
		if !slices.Contains(execNamesWithoutPattern, execName) {
			ret.Pattern = execName
			ret.patternFromBinary = true
			usedFlags["pattern"] = true
		}
	}

	debuglog.SetLevel(debuglog.LevelFromInt(ret.Debug))

	// GetDefaultConfigPath returns "" when ~/.config/fabric/config.yaml does not exist.
	if ret.Config == "" {
		if defaultConfigPath, err := util.GetDefaultConfigPath(); err == nil && defaultConfigPath != "" {
			ret.Config = defaultConfigPath
		} else if err != nil {
			debuglog.Debug(debuglog.Detailed, "Could not determine default config path: %v\n", err)
		}
	}

	if ret.Config != "" {
		var yamlFlags *Flags
		var yamlKeys map[string]any
		if yamlFlags, yamlKeys, err = loadYAMLConfig(ret.Config); err != nil {
			return
		}

		// YAML fills only the flags that the file sets and the command line did not set.
		flagsVal := reflect.ValueOf(ret).Elem()
		yamlVal := reflect.ValueOf(yamlFlags).Elem()
		flagsType := flagsVal.Type()

		for i := 0; i < flagsType.NumField(); i++ {
			field := flagsType.Field(i)
			if yamlTag := field.Tag.Get("yaml"); yamlTag != "" {
				if _, inYAML := yamlKeys[yamlTag]; inYAML && !usedFlags[yamlTag] {
					flagField := flagsVal.Field(i)
					yamlField := yamlVal.Field(i)
					if flagField.CanSet() {
						if yamlField.Type() != flagField.Type() {
							if err := assignWithConversion(flagField, yamlField); err != nil {
								debuglog.Debug(debuglog.Detailed, "Type conversion failed for %s: %v\n", yamlTag, err)
								continue
							}
						} else {
							flagField.Set(yamlField)
						}
						debuglog.Debug(debuglog.Detailed, "Applied YAML value for %s\n", yamlTag)
					}
				}
			}
		}
	}

	info, _ := os.Stdin.Stat()
	pipedToStdin := (info.Mode() & os.ModeCharDevice) == 0

	if len(args) > 0 {
		ret.Message = AppendMessage(ret.Message, strings.Join(args, " "))
	}

	if pipedToStdin {
		var pipedMessage string
		if pipedMessage, err = readStdin(); err != nil {
			return
		}
		ret.Message = AppendMessage(ret.Message, pipedMessage)
	}
	return
}

func parseDebugLevel(args []string) int {
	for i := range args {
		arg := args[i]
		if arg == "--debug" && i+1 < len(args) {
			if lvl, err := strconv.Atoi(args[i+1]); err == nil {
				return lvl
			}
		} else if after, ok := strings.CutPrefix(arg, "--debug="); ok {
			if lvl, err := strconv.Atoi(after); err == nil {
				return lvl
			}
		}
	}
	return 0
}

func assignWithConversion(targetField, sourceField reflect.Value) error {
	if sourceField.Kind() == reflect.String {
		str := sourceField.String()
		switch targetField.Kind() {
		case reflect.Int:
			// Parse as float first so "42.9" becomes 42.
			if val, err := strconv.ParseFloat(str, 64); err == nil {
				targetField.SetInt(int64(val))
				return nil
			}
			if val, err := strconv.ParseInt(str, 10, 64); err == nil {
				targetField.SetInt(val)
				return nil
			}
		case reflect.Float64:
			if val, err := strconv.ParseFloat(str, 64); err == nil {
				targetField.SetFloat(val)
				return nil
			}
		case reflect.Bool:
			if val, err := strconv.ParseBool(str); err == nil {
				targetField.SetBool(val)
				return nil
			}
		}
		return fmt.Errorf(i18n.T("cannot_convert_string"), str, targetField.Kind())
	}

	return fmt.Errorf(i18n.T("unsupported_conversion"), sourceField.Kind(), targetField.Kind())
}

// loadYAMLConfig returns the flags from the config file and the set of keys the file contains.
func loadYAMLConfig(configPath string) (*Flags, map[string]any, error) {
	absPath, err := util.GetAbsolutePath(configPath)
	if err != nil {
		return nil, nil, fmt.Errorf(i18n.T("invalid_config_path"), err)
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, fmt.Errorf(i18n.T("config_file_not_found"), absPath)
		}
		return nil, nil, fmt.Errorf(i18n.T("error_reading_config_file"), err)
	}

	config := &Flags{}
	if err := yaml.Unmarshal(data, config); err != nil {
		return nil, nil, fmt.Errorf(i18n.T("error_parsing_config_file"), err)
	}

	var values map[string]any
	if err := yaml.Unmarshal(data, &values); err != nil {
		return nil, nil, fmt.Errorf(i18n.T("error_parsing_config_file"), err)
	}

	debuglog.Debug(debuglog.Detailed, "Loaded configuration (%d bytes)\n", len(data))

	return config, values, nil
}

func readStdin() (ret string, err error) {
	reader := bufio.NewReader(os.Stdin)
	var sb strings.Builder
	for {
		if line, readErr := reader.ReadString('\n'); readErr != nil {
			if errors.Is(readErr, io.EOF) {
				sb.WriteString(line)
				break
			}
			err = fmt.Errorf(i18n.T("error_reading_piped_message"), readErr)
			return
		} else {
			sb.WriteString(line)
		}
	}
	ret = sb.String()
	return
}

// validateImageFile rejects a path that exists or has an extension other than png, jpeg, jpg, or webp.
func validateImageFile(imagePath string) error {
	if imagePath == "" {
		return nil
	}

	if _, err := os.Stat(imagePath); err == nil {
		return fmt.Errorf(i18n.T("image_file_already_exists"), imagePath)
	}

	ext := strings.ToLower(filepath.Ext(imagePath))
	validExtensions := []string{".png", ".jpeg", ".jpg", ".webp"}

	if slices.Contains(validExtensions, ext) {
		return nil
	}

	return fmt.Errorf(i18n.T("invalid_image_file_extension"), ext)
}

func validateImageParameters(imagePath, size, quality, background string, compression int) error {
	if imagePath == "" {
		if size != "" || quality != "" || background != "" || compression != 0 {
			return errors.New(i18n.T("image_parameters_require_image_file"))
		}
		return nil
	}

	if size != "" {
		validSizes := []string{"1024x1024", "1536x1024", "1024x1536", "auto"}
		valid := slices.Contains(validSizes, size)
		if !valid {
			return fmt.Errorf(i18n.T("invalid_image_size"), size)
		}
	}

	if quality != "" {
		validQualities := []string{"low", "medium", "high", "auto"}
		valid := slices.Contains(validQualities, quality)
		if !valid {
			return fmt.Errorf(i18n.T("invalid_image_quality"), quality)
		}
	}

	if background != "" {
		validBackgrounds := []string{"opaque", "transparent"}
		valid := slices.Contains(validBackgrounds, background)
		if !valid {
			return fmt.Errorf(i18n.T("invalid_image_background"), background)
		}
	}

	ext := strings.ToLower(filepath.Ext(imagePath))

	if compression != 0 { // 0 means not set
		if ext != ".jpg" && ext != ".jpeg" && ext != ".webp" {
			return fmt.Errorf(i18n.T("image_compression_jpeg_webp_only"), ext)
		}
		if compression < 0 || compression > 100 {
			return fmt.Errorf(i18n.T("image_compression_range_error"), compression)
		}
	}

	if background == "transparent" {
		if ext != ".png" && ext != ".webp" {
			return fmt.Errorf(i18n.T("transparent_background_png_webp_only"), ext)
		}
	}

	return nil
}

func (o *Flags) BuildChatOptions() (ret *domain.ChatOptions, err error) {
	if err = validateImageFile(o.ImageFile); err != nil {
		return nil, err
	}

	if err = validateImageParameters(o.ImageFile, o.ImageSize, o.ImageQuality, o.ImageBackground, o.ImageCompression); err != nil {
		return nil, err
	}

	startTag := o.ThinkStartTag
	if startTag == "" {
		startTag = "<think>"
	}
	endTag := o.ThinkEndTag
	if endTag == "" {
		endTag = "</think>"
	}

	ret = &domain.ChatOptions{
		Model:               o.Model,
		Temperature:         o.Temperature,
		TopP:                o.TopP,
		PresencePenalty:     o.PresencePenalty,
		FrequencyPenalty:    o.FrequencyPenalty,
		Raw:                 o.Raw,
		Seed:                o.Seed,
		Thinking:            o.Thinking,
		ModelContextLength:  o.ModelContextLength,
		MaxTokens:           o.MaxTokens,
		Search:              o.Search,
		SearchLocation:      o.SearchLocation,
		ImageFile:           o.ImageFile,
		ImageSize:           o.ImageSize,
		ImageQuality:        o.ImageQuality,
		ImageCompression:    o.ImageCompression,
		ImageBackground:     o.ImageBackground,
		SuppressThink:       o.SuppressThink,
		BufferStream:        o.Extract || o.ExtractLast,
		ThinkStartTag:       startTag,
		ThinkEndTag:         endTag,
		Voice:               o.Voice,
		Notification:        o.Notification || o.NotificationCommand != "",
		NotificationCommand: o.NotificationCommand,
		ShowMetadata:        o.ShowMetadata,
	}
	return
}

// BuildChatRequest is BuildChatRequestContext without a context.
func (o *Flags) BuildChatRequest(Meta string) (*domain.ChatRequest, error) {
	return o.BuildChatRequestContext(context.Background(), Meta)
}

// BuildChatRequestContext builds the chat request. ctx ends the requests for URL attachments.
func (o *Flags) BuildChatRequestContext(ctx context.Context, Meta string) (ret *domain.ChatRequest, err error) {
	ret = &domain.ChatRequest{
		ContextName:           o.Context,
		SessionName:           o.Session,
		PatternName:           o.Pattern,
		StrategyName:          o.Strategy,
		PatternVariables:      o.PatternVariables,
		InputHasVars:          o.InputHasVars,
		NoVariableReplacement: o.NoVariableReplacement,
		Meta:                  Meta,
	}

	var message *chat.ChatCompletionMessage
	if len(o.Attachments) > 0 {
		// BuildSession applies variables and {{input}} to Content, then moves it into the parts.
		message = &chat.ChatCompletionMessage{
			Role:    chat.ChatMessageRoleUser,
			Content: strings.TrimSpace(o.Message),
		}

		if message.MultiContent, err = o.attachmentParts(ctx); err != nil {
			return
		}
	} else if o.Message != "" {
		message = &chat.ChatCompletionMessage{
			Role:    chat.ChatMessageRoleUser,
			Content: strings.TrimSpace(o.Message),
		}
	}

	ret.Message = message

	if o.Language != "" {
		if langTag, langErr := language.Parse(o.Language); langErr == nil {
			ret.Language = langTag.String()
		}
	}
	return
}

// attachmentParts loads the attachments of -a as message parts.
func (o *Flags) attachmentParts(ctx context.Context) (parts []chat.ChatMessagePart, err error) {
	for _, attachmentValue := range o.Attachments {
		var attachment *domain.Attachment
		if attachment, err = domain.NewAttachmentContext(ctx, attachmentValue); err != nil {
			return
		}
		url := attachment.URL
		if url == nil {
			var base64Image string
			if base64Image, err = attachment.Base64Content(); err != nil {
				return
			}
			var mimeType string
			if mimeType, err = attachment.ResolveType(); err != nil {
				return
			}
			dataURL := fmt.Sprintf("data:%s;base64,%s", mimeType, base64Image)
			url = &dataURL
		}
		parts = append(parts, chat.ChatMessagePart{
			Type: chat.ChatMessagePartTypeImageURL,
			ImageURL: &chat.ChatMessageImageURL{
				URL: *url,
			},
		})
	}
	return
}

func (o *Flags) AppendMessage(message string) {
	o.Message = AppendMessage(o.Message, message)
}

func (o *Flags) IsChatRequest() (ret bool) {
	ret = o.Message != "" || len(o.Attachments) > 0 || o.Context != "" || o.Session != "" || o.Pattern != "" || o.Workflow != "" || o.PrintPrompt || o.TUI
	return
}

// isSearchOnly reports whether the run only prints the results of a search tool.
func (o *Flags) isSearchOnly() bool {
	return !o.IsChatRequest() && strings.TrimSpace(o.SerplySearch+o.FirecrawlSearch+o.ParallelSearch+o.SearchApiSearch+o.SerpApiSearch+
		o.SofyaSearch+o.KeenableSearch+o.SpecStreamSearch+o.ContextDevSearch+o.TinyFishSearch+o.PerplexitySearch+o.ExaSearch+o.OlostepSearch) != ""
}

func (o *Flags) WriteOutput(message string) (err error) {
	fmt.Println(message)
	if o.Output != "" {
		err = CreateOutputFile(message, o.Output)
	}
	return
}

func AppendMessage(message string, newMessage string) (ret string) {
	if message != "" {
		ret = message + "\n" + newMessage
	} else {
		ret = newMessage
	}
	return
}
