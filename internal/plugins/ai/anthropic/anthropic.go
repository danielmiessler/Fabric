package anthropic

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	neturl "net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/danielmiessler/fabric/internal/i18n"
	debuglog "github.com/danielmiessler/fabric/internal/log"
	"github.com/danielmiessler/fabric/internal/plugins"
	"github.com/danielmiessler/fabric/internal/util"
)

const (
	defaultBaseUrl = "https://api.anthropic.com/"
	anthropicHost  = "api.anthropic.com"
)

const webSearchToolName = "web_search"
const webSearchToolType = "web_search_20250305"
const sourcesHeader = "## Sources"

// Only these older models accept non-default sampling parameters. Claude
// Opus 4.7 and all later models reject them, so a model that is not in this
// list gets no temperature or top_p. New models need no change here.
var samplingParamsAllowedModels = []string{
	"claude-3",             // Claude 3, 3.5 and 3.7
	"claude-opus-4-0",      // Claude Opus 4 alias
	"claude-opus-4-2025",   // Claude Opus 4 dated ID
	"claude-opus-4@",       // Claude Opus 4 on Vertex AI
	"claude-sonnet-4-0",    // Claude Sonnet 4 alias
	"claude-sonnet-4-2025", // Claude Sonnet 4 dated ID
	"claude-sonnet-4@",     // Claude Sonnet 4 on Vertex AI
	"claude-opus-4-1",
	"claude-opus-4-5",
	"claude-opus-4-6",
	"claude-sonnet-4-5",
	"claude-sonnet-4-6",
	"claude-haiku-4-5",
}

// ModelAcceptsSamplingParams reports whether a Claude model accepts temperature and top_p.
// It matches anywhere in the ID, so Bedrock (`us.anthropic.claude-sonnet-4-5-20250929-v1:0`),
// Vertex AI (`claude-opus-4-5@20251101`) and gateway (`anthropic/claude-sonnet-4-6`) IDs
// resolve like the plain ones. Other plugins that call Claude use it too.
func ModelAcceptsSamplingParams(model string) bool {
	return slices.ContainsFunc(samplingParamsAllowedModels, func(name string) bool {
		return strings.Contains(model, name)
	})
}

// LegacyAPIVersion is the last Claude API version that accepts temperature
// and top_p. API version 2026-10-21 removes them and has no replacement
// setting. SDK v2 sends 2026-10-21 and has no fields for them.
const LegacyAPIVersion = "2023-06-01"

// SamplingOptions returns the request options that send top_p or temperature
// on a Claude request, as the model allows. Models that accept them get one
// of the two values in the JSON body, because they reject a request that sets
// both, and the request stays on LegacyAPIVersion. Other models get no
// options, so their requests use the current API version.
func SamplingOptions(opts *domain.ChatOptions) []option.RequestOption {
	if !ModelAcceptsSamplingParams(opts.Model) {
		return nil
	}
	// Send temperature also at its default value. The Fabric default is 0.7,
	// and the API default is 1.0.
	key, value := "temperature", opts.Temperature
	if opts.TopP != domain.DefaultTopP {
		key, value = "top_p", opts.TopP
	}
	return []option.RequestOption{
		option.WithHeader("anthropic-version", LegacyAPIVersion),
		option.WithJSONSet(key, value),
	}
}

// samplingOptions returns the sampling options for params. With a thinking
// budget, the API accepts only a temperature of 1 or a top_p from 0.95 to 1,
// and gives a 400 error for other values. The Fabric defaults are not in these
// ranges, so a request with a thinking budget sends only a valid top_p.
//
// https://platform.claude.com/docs/en/build-with-claude/thinking/reference/configuration#sampling-parameters
func samplingOptions(params anthropic.MessageNewParams, opts *domain.ChatOptions) []option.RequestOption {
	if params.Thinking.OfEnabled != nil && (opts.TopP < 0.95 || opts.TopP > 1) {
		return nil
	}
	return SamplingOptions(opts)
}

// These models reject the legacy `thinking.type=enabled` and `budget_tokens`
// shape. Requests to them use `thinking.type=adaptive` with
// `output_config.effort`. For the legacy shape, the API returns this error:
//
//	"thinking.type.enabled" is not supported for this model.
//	Use "thinking.type.adaptive" and "output_config.effort" to control
//	thinking behavior.
var adaptiveThinkingPrefixes = []string{
	"claude-opus-4-7",
	"claude-opus-4-8",
	"claude-opus-5",
	"claude-sonnet-5",
	"claude-haiku-5",
	"claude-fable-5",
	"claude-mythos-5",
}

// These models reject `thinking.type=disabled`, so thinking can't be turned
// off. Claude Sonnet 5.5's lowest setting is `thinking.type=between_tools`.
// The others get adaptive thinking at the lowest effort.
var thinkingDisabledRejectedPrefixes = []string{
	"claude-opus-5-5",
	"claude-sonnet-5-5",
	"claude-fable-5",
	"claude-mythos",
}

func modelRejectsDisabledThinking(model string) bool {
	return slices.ContainsFunc(thinkingDisabledRejectedPrefixes, func(prefix string) bool {
		return strings.HasPrefix(model, prefix)
	})
}

func modelUsesAdaptiveThinking(model string) bool {
	return slices.ContainsFunc(adaptiveThinkingPrefixes, func(prefix string) bool {
		return strings.HasPrefix(model, prefix)
	})
}

// effortForBudget changes a numeric --thinking value into an effort level for
// adaptive models, which have no budget_tokens. It returns the lowest level
// with a budget equal to or more than tokens. Values above the high budget get
// high. For example, `--thinking=2048` and `--thinking=medium` both give medium.
func effortForBudget(tokens int64) anthropic.OutputConfigEffort {
	switch {
	case tokens <= domain.TokenBudgetLow:
		return anthropic.OutputConfigEffortLow
	case tokens <= domain.TokenBudgetMedium:
		return anthropic.OutputConfigEffortMedium
	default:
		return anthropic.OutputConfigEffortHigh
	}
}

func NewClient() (ret *Client) {
	vendorName := "Anthropic"
	ret = &Client{}

	ret.PluginBase = plugins.NewVendorPluginBase(vendorName, ret.configure)

	ret.ApiBaseURL = ret.AddSetupQuestion("API Base URL", false)
	ret.ApiBaseURL.Value = defaultBaseUrl
	ret.ApiKey = ret.PluginBase.AddSetupQuestion("API key", false)

	ret.maxTokens = 4096
	ret.models = []string{
		string(anthropic.ModelClaudeFable5_2),
		string(anthropic.ModelClaudeMythos5_2),
		string(anthropic.ModelClaudeOpus5_5),
		string(anthropic.ModelClaudeFable5_1),
		string(anthropic.ModelClaudeSonnet5_5),
		string(anthropic.ModelClaudeHaiku5_5),
		string(anthropic.ModelClaudeMythos5_1),
		string(anthropic.ModelClaudeMythos5),
		string(anthropic.ModelClaudeFable5),
		string(anthropic.ModelClaudeSonnet5),
		string(anthropic.ModelClaudeOpus5),
		string(anthropic.ModelClaudeOpus4_8),
		string(anthropic.ModelClaudeOpus4_7),
		string(anthropic.ModelClaudeSonnet4_6),
		string(anthropic.ModelClaudeOpus4_6),
		string(anthropic.ModelClaudeOpus4_5_20251101),
		string(anthropic.ModelClaudeOpus4_5),
		string(anthropic.ModelClaudeHaiku4_5),
		string(anthropic.ModelClaudeHaiku4_5_20251001),
	}

	// context1M is the beta header for the 1M-token context window. Models with
	// a 1M window use it by default, so the header is not necessary. The code
	// still sends the header as a precaution. If a request with the header gets
	// an error, Send and SendStream send the request again without the header.
	// Only models with a 1M window belong in this map.
	//
	// Window sizes by model:
	// https://platform.claude.com/docs/en/build-with-claude/context-windows#context-window-sizes-by-model
	// Sonnet 4.5, Opus 4.5, Opus 4.1, and Haiku 4.5 have a 200K window, so they
	// are not in the map.
	const context1M = "context-1m-2025-08-07"
	ret.modelBetas = map[string][]string{
		string(anthropic.ModelClaudeFable5_2):  {context1M},
		string(anthropic.ModelClaudeMythos5_2): {context1M},
		string(anthropic.ModelClaudeOpus5_5):   {context1M},
		string(anthropic.ModelClaudeFable5_1):  {context1M},
		string(anthropic.ModelClaudeSonnet5_5): {context1M},
		string(anthropic.ModelClaudeHaiku5_5):  {context1M},
		string(anthropic.ModelClaudeMythos5_1): {context1M},
		string(anthropic.ModelClaudeMythos5):   {context1M},
		string(anthropic.ModelClaudeFable5):    {context1M},
		string(anthropic.ModelClaudeOpus5):     {context1M},
		string(anthropic.ModelClaudeSonnet5):   {context1M},

		string(anthropic.ModelClaudeOpus4_8): {context1M},
		string(anthropic.ModelClaudeOpus4_7): {context1M},
		string(anthropic.ModelClaudeOpus4_6): {context1M},

		string(anthropic.ModelClaudeSonnet4_6): {context1M},
	}

	return
}

// IsConfigured returns true if the API key is configured
func (an *Client) IsConfigured() bool {
	if an.ApiKey.Value != "" {
		return true
	}

	return false
}

type Client struct {
	*plugins.PluginBase
	ApiBaseURL *plugins.SetupQuestion
	ApiKey     *plugins.SetupQuestion

	maxTokens  int
	models     []string
	modelBetas map[string][]string

	client anthropic.Client
}

func (an *Client) Setup() (err error) {
	if err = an.PluginBase.Ask(an.Name); err != nil {
		return
	}

	err = an.configure()
	return
}

// splitUserInfo returns raw without the user name and password. The SDK
// puts the request URL in its error messages, so the credentials must not
// stay in the URL. The second value is nil when raw has none.
func splitUserInfo(raw string) (string, *neturl.Userinfo) {
	u, err := neturl.Parse(raw)
	if err != nil || u.User == nil {
		return raw, nil
	}
	info := u.User
	u.User = nil
	return u.String(), info
}

func (an *Client) configure() (err error) {
	opts := []option.RequestOption{}

	baseURL, userInfo := splitUserInfo(an.ApiBaseURL.Value)
	if baseURL != "" {
		opts = append(opts, option.WithBaseURL(baseURL))
	}

	opts = append(opts, option.WithAPIKey(an.ApiKey.Value))

	// SDK v2 sends the key as "Authorization: Bearer", and the Claude API gets
	// it in that header. A proxy at a custom base URL can read only X-Api-Key,
	// as SDK v1 sent it, so a custom base URL gets the key in that header only.
	// The API expects one credential for each request.
	if u, err := neturl.Parse(an.ApiBaseURL.Value); an.ApiBaseURL.Value != "" && (err != nil || u.Hostname() != anthropicHost) {
		opts = append(opts, option.WithHeader("X-Api-Key", an.ApiKey.Value), option.WithHeaderDel("Authorization"))
		// Go sent the credentials of the URL as Basic auth. Keep that, now that the URL has none.
		if userInfo != nil {
			password, _ := userInfo.Password()
			basic := base64.StdEncoding.EncodeToString([]byte(userInfo.Username() + ":" + password))
			opts = append(opts, option.WithHeader("Authorization", "Basic "+basic))
		}
	}

	an.client = anthropic.NewClient(opts...)
	return
}

func (an *Client) ListModels(context.Context) (ret []string, err error) {
	return an.models, nil
}

// parseThinking changes a thinking level into the thinking shape for model.
// It returns a non-empty effort only for adaptive models. The caller must then
// set params.OutputConfig.Effort, because an adaptive request has no budget
// and gets its level from effort.
func parseThinking(level domain.ThinkingLevel, model string) (
	thinking anthropic.ThinkingConfigParamUnion, effort anthropic.OutputConfigEffort, ok bool) {

	lower := strings.ToLower(string(level))
	adaptive := modelUsesAdaptiveThinking(model)
	adaptiveThinking := anthropic.ThinkingConfigParamUnion{OfAdaptive: &anthropic.ThinkingConfigAdaptiveParam{}}

	switch domain.ThinkingLevel(lower) {
	case domain.ThinkingOff:
		if modelRejectsDisabledThinking(model) {
			if strings.HasPrefix(model, "claude-sonnet-5-5") {
				betweenTools := anthropic.NewThinkingConfigBetweenToolsParam()
				return anthropic.ThinkingConfigParamUnion{OfBetweenTools: &betweenTools}, "", true
			}
			return adaptiveThinking, anthropic.OutputConfigEffortLow, true
		}
		disabled := anthropic.NewThinkingConfigDisabledParam()
		return anthropic.ThinkingConfigParamUnion{OfDisabled: &disabled}, "", true
	case domain.ThinkingLow, domain.ThinkingMedium, domain.ThinkingHigh:
		if adaptive {
			// The level names are also the effort names.
			return adaptiveThinking, anthropic.OutputConfigEffort(lower), true
		}
		return anthropic.ThinkingConfigParamOfEnabled(domain.ThinkingBudgets[domain.ThinkingLevel(lower)]), "", true
	default:
		if tokens, err := strconv.ParseInt(lower, 10, 64); err == nil && tokens >= 1 && tokens <= 10000 {
			if adaptive {
				return adaptiveThinking, effortForBudget(tokens), true
			}
			// The API gives a 400 error for a budget of less than 1024 tokens.
			return anthropic.ThinkingConfigParamOfEnabled(max(tokens, domain.TokenBudgetLow)), "", true
		}
	}
	return anthropic.ThinkingConfigParamUnion{}, "", false
}

func (an *Client) SendStream(
	ctx context.Context, msgs []*chat.ChatCompletionMessage, opts *domain.ChatOptions, channel chan domain.StreamUpdate,
) (err error) {
	defer close(channel)

	messages := ToMessages(msgs)
	if len(messages) == 0 {
		// No messages remain after normalization. This is not an error.
		return
	}

	params := an.buildMessageParams(messages, opts)
	samplingOpts := samplingOptions(params, opts)
	betas := an.modelBetas[opts.Model]
	stream := an.client.Messages.NewStreaming(ctx, params, withBetas(samplingOpts, betas)...)
	if stream.Err() != nil && len(betas) > 0 {
		debuglog.Debug(debuglog.Basic, "Anthropic beta feature %s failed: %v\n", strings.Join(betas, ","), stream.Err())
		_ = stream.Close()
		stream = an.client.Messages.NewStreaming(ctx, params, samplingOpts...)
	}
	defer func() {
		_ = stream.Close()
	}()

	var citations []anthropic.TextCitationUnion
	var inputTokens, outputTokens int64
	var completed bool
	for stream.Next() {
		event := stream.Current()
		if event.Type == "message_stop" {
			completed = true
			break
		}

		if event.Delta.Text != "" {
			channel <- domain.StreamUpdate{
				Type:    domain.StreamTypeContent,
				Content: event.Delta.Text,
			}
		}

		// Each citation comes in its own citations_delta event.
		if event.Delta.Type == "citations_delta" {
			citations = append(citations, anthropic.TextCitationUnion(event.Delta.Citation))
		}

		// Anthropic splits streaming token counts across message_start (prompt
		// input_tokens) and message_delta (cumulative output_tokens and any
		// updated input_tokens). Combine them and emit one final usage update.
		if event.Message.Usage.InputTokens != 0 || event.Message.Usage.OutputTokens != 0 {
			inputTokens = event.Message.Usage.InputTokens
			outputTokens = event.Message.Usage.OutputTokens
		} else if event.Usage.InputTokens != 0 || event.Usage.OutputTokens != 0 {
			if event.Usage.InputTokens != 0 {
				inputTokens = event.Usage.InputTokens
			}
			if event.Usage.OutputTokens != 0 {
				outputTokens = event.Usage.OutputTokens
			}
		}
	}

	// A clean HTTP EOF before message_stop is still a truncated reply.
	streamErr := stream.Err()
	if streamErr == nil && !completed {
		streamErr = io.ErrUnexpectedEOF
	}
	if streamErr != nil {
		err = fmt.Errorf(i18n.T("anthropic_stream_error"), streamErr)
		return
	}

	if sources := formatSources(citations); sources != "" {
		channel <- domain.StreamUpdate{
			Type:    domain.StreamTypeContent,
			Content: sources,
		}
	}

	if inputTokens != 0 || outputTokens != 0 {
		channel <- domain.StreamUpdate{
			Type: domain.StreamTypeUsage,
			Usage: &domain.UsageMetadata{
				InputTokens:  int(inputTokens),
				OutputTokens: int(outputTokens),
				TotalTokens:  int(inputTokens + outputTokens),
			},
		}
	}
	return
}

// withBetas returns reqOpts with an anthropic-beta header for betas.
// It does not change reqOpts.
func withBetas(reqOpts []option.RequestOption, betas []string) []option.RequestOption {
	if len(betas) == 0 {
		return reqOpts
	}
	return append(reqOpts, option.WithHeader("anthropic-beta", strings.Join(betas, ",")))
}

func (an *Client) buildMessageParams(msgs []anthropic.MessageParam, opts *domain.ChatOptions) (
	params anthropic.MessageNewParams) {

	maxTokens := an.maxTokens
	if opts.MaxTokens > 0 {
		maxTokens = opts.MaxTokens
	}

	params = anthropic.MessageNewParams{
		Model:     anthropic.Model(opts.Model),
		MaxTokens: int64(maxTokens),
		Messages:  msgs,
	}

	if opts.Search {
		webTool := anthropic.WebSearchTool20250305Param{
			Name:         webSearchToolName,
			Type:         webSearchToolType,
			CacheControl: anthropic.NewCacheControlEphemeralParam(),
		}

		if opts.SearchLocation != "" {
			webTool.UserLocation.Type = "approximate"
			webTool.UserLocation.Timezone = anthropic.Opt(opts.SearchLocation)
		}

		params.Tools = []anthropic.ToolUnionParam{
			{OfWebSearchTool20250305: &webTool},
		}
	}

	if t, effort, ok := parseThinking(opts.Thinking, opts.Model); ok {
		params.Thinking = t
		params.OutputConfig.Effort = effort
		// max_tokens includes the thinking tokens and must be more than the
		// budget. The default value is for the answer, so add the budget to it.
		// A value from the user is the limit for both and does not change.
		if t.OfEnabled != nil && opts.MaxTokens <= 0 {
			params.MaxTokens += t.OfEnabled.BudgetTokens
		}
	}

	return
}

func (an *Client) Send(ctx context.Context, msgs []*chat.ChatCompletionMessage, opts *domain.ChatOptions) (
	ret string, err error) {

	messages := ToMessages(msgs)
	if len(messages) == 0 {
		// No messages remain after normalization. This is not an error.
		return
	}

	var message *anthropic.Message
	params := an.buildMessageParams(messages, opts)
	samplingOpts := samplingOptions(params, opts)
	betas := an.modelBetas[opts.Model]
	if message, err = an.client.Messages.New(ctx, params, withBetas(samplingOpts, betas)...); err != nil {
		if len(betas) > 0 {
			debuglog.Debug(debuglog.Basic, "Anthropic beta feature %s failed: %v\n", strings.Join(betas, ","), err)
			if message, err = an.client.Messages.New(ctx, params, samplingOpts...); err != nil {
				return
			}
		} else {
			return
		}
	}

	var textParts []string
	var citations []anthropic.TextCitationUnion

	for _, block := range message.Content {
		if block.Type == "text" && block.Text != "" {
			textParts = append(textParts, block.Text)
			citations = append(citations, block.Citations...)
		}
	}

	ret = strings.Join(textParts, "") + formatSources(citations)

	return
}

// formatSources returns the sources section for the web search citations of a
// reply, without duplicates. It returns an empty string if there are none.
func formatSources(citations []anthropic.TextCitationUnion) string {
	var sources []string
	citationMap := make(map[string]bool) // To prevent duplicate citations

	for _, citation := range citations {
		if citation.Type == "web_search_result_location" {
			citationKey := citation.URL + "|" + citation.Title
			if !citationMap[citationKey] {
				citationMap[citationKey] = true
				citationText := fmt.Sprintf("- [%s](%s)", citation.Title, citation.URL)
				if citation.CitedText != "" {
					citationText += fmt.Sprintf(" - \"%s\"", citation.CitedText)
				}
				sources = append(sources, citationText)
			}
		}
	}

	if len(sources) == 0 {
		return ""
	}
	return "\n\n" + sourcesHeader + "\n\n" + strings.Join(sources, "\n")
}

// ToMessages changes chat messages into Claude messages. The VertexAI plugin
// uses it too.
func ToMessages(msgs []*chat.ChatCompletionMessage) (ret []anthropic.MessageParam) {
	// Normalization rules:
	// - The code puts system content at the start of the next user message.
	//   A session can have system content for each turn. The code ignores
	//   system content that is the same as that of the turn before it.
	// - Two messages in a row must not have the same role.
	// - The code ignores empty messages.

	var anthropicMessages []anthropic.MessageParam
	var systemContent, lastSystemContent string

	lastRoleWasUser := false

	for _, msg := range msgs {
		if strings.TrimSpace(msg.Content) == "" && len(msg.MultiContent) == 0 {
			continue
		}

		switch msg.Role {
		case chat.ChatMessageRoleSystem:
			systemText := messageTextFromParts(msg)
			if systemText == "" {
				continue
			}
			if systemContent != "" {
				systemContent += "\n" + systemText
			} else {
				systemContent = systemText
			}
		case chat.ChatMessageRoleUser:
			blocks := contentBlocksFromMessage(msg)
			if len(blocks) == 0 {
				continue
			}
			if systemContent != "" && systemContent != lastSystemContent {
				blocks = prependSystemContentToBlocks(systemContent, blocks)
			}
			// A turn without system content clears lastSystemContent. Its user
			// message can contain a different pattern.
			lastSystemContent, systemContent = systemContent, ""
			if lastRoleWasUser {
				// Add a short assistant message between two user messages.
				// The chatter.go flow does not usually send this sequence.
				anthropicMessages = append(anthropicMessages, anthropic.NewAssistantMessage(anthropic.NewTextBlock("Okay.")))
			}
			anthropicMessages = append(anthropicMessages, anthropic.NewUserMessage(blocks...))
			lastRoleWasUser = true
		case chat.ChatMessageRoleAssistant:
			// The system content is not in a message yet. Put it in a new user
			// message before this assistant message.
			if systemContent != "" && systemContent != lastSystemContent {
				anthropicMessages = append(anthropicMessages, anthropic.NewUserMessage(anthropic.NewTextBlock(systemContent)))
				lastRoleWasUser = true
				lastSystemContent = systemContent
			} else if !lastRoleWasUser && len(anthropicMessages) > 0 {
				// Add a short user message between two assistant messages.
				anthropicMessages = append(anthropicMessages, anthropic.NewUserMessage(anthropic.NewTextBlock("Hi")))
				lastRoleWasUser = true
			}
			systemContent = ""
			anthropicMessages = append(anthropicMessages, anthropic.NewAssistantMessage(anthropic.NewTextBlock(msg.Content)))
			lastRoleWasUser = false
		default:
			continue
		}
	}

	if len(anthropicMessages) == 0 && systemContent != "" {
		anthropicMessages = append(anthropicMessages, anthropic.NewUserMessage(anthropic.NewTextBlock(systemContent)))
	}

	return anthropicMessages
}

// messageTextFromParts returns the text in Content and in the text parts of
// MultiContent, with a newline between each.
func messageTextFromParts(msg *chat.ChatCompletionMessage) string {
	textParts := []string{}
	if strings.TrimSpace(msg.Content) != "" {
		textParts = append(textParts, msg.Content)
	}
	for _, part := range msg.MultiContent {
		if part.Type == chat.ChatMessagePartTypeText && strings.TrimSpace(part.Text) != "" {
			textParts = append(textParts, part.Text)
		}
	}
	return strings.Join(textParts, "\n")
}

// contentBlocksFromMessage makes Anthropic content blocks from the text, image,
// and PDF content of a chat message. Images and PDFs can be data URLs or remote URLs.
func contentBlocksFromMessage(msg *chat.ChatCompletionMessage) []anthropic.ContentBlockParamUnion {
	var blocks []anthropic.ContentBlockParamUnion
	if strings.TrimSpace(msg.Content) != "" {
		blocks = append(blocks, anthropic.NewTextBlock(msg.Content))
	}
	for _, part := range msg.MultiContent {
		switch part.Type {
		case chat.ChatMessagePartTypeText:
			if strings.TrimSpace(part.Text) != "" {
				blocks = append(blocks, anthropic.NewTextBlock(part.Text))
			}
		case chat.ChatMessagePartTypeImageURL:
			if part.ImageURL == nil || strings.TrimSpace(part.ImageURL.URL) == "" {
				continue
			}
			if block, ok := contentBlockFromAttachmentURL(part.ImageURL.URL); ok {
				blocks = append(blocks, block)
			}
		}
	}
	return blocks
}

// prependSystemContentToBlocks puts systemContent at the start of blocks. If the first
// block is text, it adds systemContent and a blank line to the start of that text.
// If not, it adds a new text block at the start.
func prependSystemContentToBlocks(systemContent string, blocks []anthropic.ContentBlockParamUnion) []anthropic.ContentBlockParamUnion {
	if len(blocks) == 0 {
		return []anthropic.ContentBlockParamUnion{anthropic.NewTextBlock(systemContent)}
	}
	if blocks[0].OfText != nil {
		blocks[0].OfText.Text = systemContent + "\n\n" + blocks[0].OfText.Text
		return blocks
	}
	return append([]anthropic.ContentBlockParamUnion{anthropic.NewTextBlock(systemContent)}, blocks...)
}

// contentBlockFromAttachmentURL makes an Anthropic content block from an attachment URL.
// A data URL gives an image block or a PDF block, from its MIME type and base64 data.
// A remote URL gives a PDF document block if its path has a .pdf extension, and an
// image block if not. It returns false for a data URL that it cannot parse or that
// has an unsupported MIME type.
func contentBlockFromAttachmentURL(url string) (anthropic.ContentBlockParamUnion, bool) {
	if strings.HasPrefix(url, "data:") {
		mimeType, data, ok := parseDataURL(url)
		if !ok {
			debuglog.Debug(debuglog.Basic, "contentBlockFromAttachmentURL: failed to parse data URL")
			return anthropic.ContentBlockParamUnion{}, false
		}
		if strings.EqualFold(mimeType, "application/pdf") {
			return anthropic.NewDocumentBlock(anthropic.Base64PDFSourceParam{Data: data}), true
		}
		if normalized := normalizeImageMimeType(mimeType); normalized != "" {
			return anthropic.NewImageBlockBase64(normalized, data), true
		}
		debuglog.Debug(debuglog.Basic, "contentBlockFromAttachmentURL: unsupported MIME type %s", mimeType)
		return anthropic.ContentBlockParamUnion{}, false
	}
	if util.IsPDFURL(url) {
		return anthropic.NewDocumentBlock(anthropic.URLPDFSourceParam{URL: url}), true
	}
	return anthropic.NewImageBlock(anthropic.URLImageSourceParam{URL: url}), true
}

// parseDataURL returns the MIME type and the base64 data of an RFC 2397 data URL.
// It returns ok=false for a data URL that is not base64-encoded.
func parseDataURL(value string) (mimeType string, data string, ok bool) {
	if !strings.HasPrefix(value, "data:") {
		return "", "", false
	}
	withoutPrefix := strings.TrimPrefix(value, "data:")
	parts := strings.SplitN(withoutPrefix, ",", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	meta := strings.TrimSpace(parts[0])
	data = strings.TrimSpace(parts[1])
	if data == "" {
		return "", "", false
	}
	metaParts := strings.Split(meta, ";")
	mimeType = strings.TrimSpace(metaParts[0])
	if mimeType == "" {
		return "", "", false
	}
	hasBase64 := false
	for _, part := range metaParts[1:] {
		if strings.EqualFold(strings.TrimSpace(part), "base64") {
			hasBase64 = true
			break
		}
	}
	if !hasBase64 {
		debuglog.Debug(debuglog.Basic, "parseDataURL: data URL without base64 encoding is not supported")
		return "", "", false
	}
	return mimeType, data, true
}

// normalizeImageMimeType returns the standard form of an image MIME type, or an empty
// string if the Anthropic API does not accept the type. The API accepts image/jpeg,
// image/png, image/gif, and image/webp.
// See: https://platform.claude.com/docs/en/build-with-claude/vision
func normalizeImageMimeType(mimeType string) string {
	switch strings.ToLower(strings.TrimSpace(mimeType)) {
	case "image/jpg", "image/jpeg":
		return "image/jpeg"
	case "image/png":
		return "image/png"
	case "image/gif":
		return "image/gif"
	case "image/webp":
		return "image/webp"
	default:
		return ""
	}
}
