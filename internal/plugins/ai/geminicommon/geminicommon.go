// Package geminicommon holds helpers shared by the gemini and vertexai vendors.
package geminicommon

import (
	"context"
	"fmt"
	"strings"

	"github.com/danielmiessler/fabric/internal/i18n"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/util"
	"github.com/gabriel-vasile/mimetype"
	"google.golang.org/genai"
)

// Citation formatting constants
const (
	CitationHeader    = "\n\n## Sources\n\n"
	CitationSeparator = "\n"
	CitationFormat    = "- [%s](%s)"
)

// attachmentDialControl checks the IP address of each connection for a remote
// attachment. A test replaces it to connect to an httptest server.
var attachmentDialControl = util.DenyNonPublicAddress

// ConvertMessages converts fabric chat messages to genai Content format.
// It returns an error if it cannot read an attachment.
// Gemini's API only accepts "user" and "model" roles, so other roles are mapped to "user".
func ConvertMessages(ctx context.Context, msgs []*chat.ChatCompletionMessage) ([]*genai.Content, error) {
	var contents []*genai.Content

	for _, msg := range msgs {
		content := &genai.Content{Parts: []*genai.Part{}}

		switch msg.Role {
		case chat.ChatMessageRoleAssistant:
			content.Role = "model"
		case chat.ChatMessageRoleUser:
			content.Role = "user"
		case chat.ChatMessageRoleSystem, chat.ChatMessageRoleDeveloper, chat.ChatMessageRoleFunction, chat.ChatMessageRoleTool:
			content.Role = "user"
		default:
			content.Role = "user"
		}

		if strings.TrimSpace(msg.Content) != "" {
			content.Parts = append(content.Parts, &genai.Part{Text: msg.Content})
		}

		for _, part := range msg.MultiContent {
			switch part.Type {
			case chat.ChatMessagePartTypeText:
				content.Parts = append(content.Parts, &genai.Part{Text: part.Text})
			case chat.ChatMessagePartTypeImageURL:
				if part.ImageURL == nil || part.ImageURL.URL == "" {
					continue
				}
				data, err := util.LoadAttachment(ctx, part.ImageURL.URL, attachmentDialControl)
				if err != nil {
					return nil, err
				}
				// Gemini takes images, PDF, audio and video as inline data.
				mimeType, _, _ := strings.Cut(mimetype.Detect(data).String(), ";")
				content.Parts = append(content.Parts, genai.NewPartFromBytes(data, mimeType))
			}
		}

		// Google requires at least one part in each content. A session can have
		// a message without text, so skip that message.
		if len(content.Parts) == 0 {
			continue
		}
		contents = append(contents, content)
	}

	return contents, nil
}

// ExtractText extracts just the text parts from a Gemini response. Thought
// summaries (parts with Thought set, returned when --thinking asks for them)
// are model reasoning, not answer text, so they are left out.
func ExtractText(response *genai.GenerateContentResponse) string {
	if response == nil {
		return ""
	}

	var builder strings.Builder
	for _, candidate := range response.Candidates {
		if candidate == nil || candidate.Content == nil {
			continue
		}
		for _, part := range candidate.Content.Parts {
			if part != nil && !part.Thought && part.Text != "" {
				builder.WriteString(part.Text)
			}
		}
	}
	return builder.String()
}

// OutputTokenCount returns the tokens the model generated: the visible answer
// plus the thinking tokens, which Gemini reports separately but bills as output
// and counts in TotalTokenCount.
func OutputTokenCount(usage *genai.GenerateContentResponseUsageMetadata) int {
	return int(usage.CandidatesTokenCount) + int(usage.ThoughtsTokenCount)
}

// BlockedError returns an error when Gemini refused to answer: the prompt was blocked
// (no candidates, and the reason is in the prompt feedback), or the answer stopped
// because of a safety or content filter. Without it such a response looks like an empty
// answer. It returns nil for an ordinary response, including one cut off by max tokens.
func BlockedError(response *genai.GenerateContentResponse) error {
	if response == nil {
		return nil
	}
	if feedback := response.PromptFeedback; feedback != nil && feedback.BlockReason != "" {
		return reasonError(i18n.T("gemini_prompt_blocked"), string(feedback.BlockReason), feedback.BlockReasonMessage)
	}
	for _, candidate := range response.Candidates {
		if candidate == nil {
			continue
		}
		switch candidate.FinishReason {
		case genai.FinishReasonSafety, genai.FinishReasonRecitation, genai.FinishReasonBlocklist,
			genai.FinishReasonProhibitedContent, genai.FinishReasonSPII, genai.FinishReasonImageSafety,
			genai.FinishReasonImageProhibitedContent, genai.FinishReasonImageRecitation:
			return reasonError(i18n.T("gemini_response_stopped"), string(candidate.FinishReason), candidate.FinishMessage)
		}
	}
	return nil
}

func reasonError(prefix, reason, message string) error {
	if message != "" {
		reason += " (" + message + ")"
	}
	return fmt.Errorf("%s: %s", prefix, reason)
}

// ExtractTextWithCitations extracts text content from the response and appends
// any web citations in a standardized format.
func ExtractTextWithCitations(response *genai.GenerateContentResponse) string {
	if response == nil {
		return ""
	}

	text := ExtractText(response)
	citations := ExtractCitations(response)
	if len(citations) > 0 {
		return text + CitationHeader + strings.Join(citations, CitationSeparator)
	}
	return text
}

// ExtractCitations extracts web citations from grounding metadata.
func ExtractCitations(response *genai.GenerateContentResponse) []string {
	if response == nil || len(response.Candidates) == 0 {
		return nil
	}

	citationMap := make(map[string]bool)
	var citations []string
	for _, candidate := range response.Candidates {
		if candidate == nil || candidate.GroundingMetadata == nil {
			continue
		}
		chunks := candidate.GroundingMetadata.GroundingChunks
		if len(chunks) == 0 {
			continue
		}
		for _, chunk := range chunks {
			if chunk == nil || chunk.Web == nil {
				continue
			}
			uri := chunk.Web.URI
			title := chunk.Web.Title
			if uri == "" || title == "" {
				continue
			}
			key := uri + "|" + title
			if !citationMap[key] {
				citationMap[key] = true
				citations = append(citations, fmt.Sprintf(CitationFormat, title, uri))
			}
		}
	}
	return citations
}
