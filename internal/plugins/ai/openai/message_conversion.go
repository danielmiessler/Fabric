package openai

import (
	neturl "net/url"
	"path"
	"strings"

	"github.com/danielmiessler/fabric/internal/chat"
)

// MessageConversionResult holds the common conversion result
type MessageConversionResult struct {
	Role            string
	Content         string
	MultiContent    []chat.ChatMessagePart
	HasMultiContent bool
}

func convertMessageCommon(msg chat.ChatCompletionMessage) MessageConversionResult {
	// A session file can have an image part with no image_url. Skip it,
	// because the converters read ImageURL.URL.
	var parts []chat.ChatMessagePart
	for _, p := range msg.MultiContent {
		if p.Type != chat.ChatMessagePartTypeImageURL || p.ImageURL != nil {
			parts = append(parts, p)
		}
	}
	return MessageConversionResult{
		Role:            msg.Role,
		Content:         msg.Content,
		MultiContent:    parts,
		HasMultiContent: len(parts) > 0,
	}
}

// isPDF returns true for a data URL with the PDF MIME type, and for a remote URL
// whose path has a .pdf extension.
func isPDF(url string) bool {
	if rest, ok := strings.CutPrefix(url, "data:"); ok {
		mimeType, _, _ := strings.Cut(rest, ";")
		return strings.EqualFold(mimeType, "application/pdf")
	}
	parsed, err := neturl.Parse(url)
	return err == nil && strings.EqualFold(path.Ext(parsed.Path), ".pdf")
}
