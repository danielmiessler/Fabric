package bedrock

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/util"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
	"github.com/gabriel-vasile/mimetype"
)

// documentPrompt is the text of a message that has a document and no text.
// Converse rejects a document in a message without a text block.
const documentPrompt = "Use the attached document."

// attachmentDialControl checks the IP address of each connection for a remote
// attachment. A test replaces it to connect to an httptest server.
var attachmentDialControl = util.DenyNonPublicAddress

// toMessages converts chat messages to Bedrock Converse messages. System
// messages get the user role, because they hold the pattern text and the user
// input together. Messages with any other role, and messages with no content,
// are dropped. It returns an error if it cannot read or send an attachment, or
// if an assistant message has an attachment.
func (c *BedrockClient) toMessages(ctx context.Context, inputMessages []*chat.ChatCompletionMessage) (messages []types.Message, err error) {
	roles := map[string]types.ConversationRole{
		chat.ChatMessageRoleUser:      types.ConversationRoleUser,
		chat.ChatMessageRoleAssistant: types.ConversationRoleAssistant,
		chat.ChatMessageRoleSystem:    types.ConversationRoleUser,
	}

	documents := 0
	for _, msg := range inputMessages {
		role, ok := roles[msg.Role]
		if !ok {
			continue
		}

		var content []types.ContentBlock
		hasText, hasDocument := false, false
		addText := func(text string) {
			// Converse rejects a blank text block.
			if strings.TrimSpace(text) != "" {
				content = append(content, &types.ContentBlockMemberText{Value: text})
				hasText = true
			}
		}

		addText(msg.Content)
		for _, part := range msg.MultiContent {
			switch part.Type {
			case chat.ChatMessagePartTypeText:
				addText(part.Text)
			case chat.ChatMessagePartTypeImageURL:
				if part.ImageURL == nil || part.ImageURL.URL == "" {
					continue
				}
				// Converse accepts images and documents only in user messages.
				if role != types.ConversationRoleUser {
					return nil, errors.New(i18n.T("bedrock_attachment_requires_user_role"))
				}
				var data []byte
				if data, err = util.LoadAttachment(ctx, part.ImageURL.URL, attachmentDialControl); err != nil {
					return nil, err
				}
				mime := mimetype.Detect(data)
				if format, ok := imageFormat(mime); ok {
					content = append(content, &types.ContentBlockMemberImage{Value: types.ImageBlock{
						Format: format,
						Source: &types.ImageSourceMemberBytes{Value: data},
					}})
				} else if format, ok := documentFormat(mime); ok {
					// The names must be different in one request. The model can read
					// the name, so it does not come from the file.
					documents++
					hasDocument = true
					content = append(content, &types.ContentBlockMemberDocument{Value: types.DocumentBlock{
						Name:   aws.String(fmt.Sprintf("Document %d", documents)),
						Format: format,
						Source: &types.DocumentSourceMemberBytes{Value: data},
					}})
				} else {
					return nil, fmt.Errorf(i18n.T("bedrock_unsupported_attachment_type"), mime.String())
				}
			}
		}

		if hasDocument && !hasText {
			addText(documentPrompt)
		}
		if len(content) > 0 {
			messages = append(messages, types.Message{Role: role, Content: content})
		}
	}

	return
}

// imageFormat returns the Converse format of an image. The result is false for
// a file that Converse does not accept as an image.
func imageFormat(mime *mimetype.MIME) (types.ImageFormat, bool) {
	switch {
	case mime.Is("image/png"):
		return types.ImageFormatPng, true
	case mime.Is("image/jpeg"):
		return types.ImageFormatJpeg, true
	case mime.Is("image/gif"):
		return types.ImageFormatGif, true
	case mime.Is("image/webp"):
		return types.ImageFormatWebp, true
	}
	return "", false
}

// documentFormat returns the Converse format of a document. A text file with no
// format of its own, such as source code, is "txt". The result is false for a
// file that Converse does not accept as a document.
func documentFormat(mime *mimetype.MIME) (types.DocumentFormat, bool) {
	switch {
	case mime.Is("application/pdf"):
		return types.DocumentFormatPdf, true
	case mime.Is("application/msword"):
		return types.DocumentFormatDoc, true
	case mime.Is("application/vnd.openxmlformats-officedocument.wordprocessingml.document"):
		return types.DocumentFormatDocx, true
	case mime.Is("application/vnd.ms-excel"):
		return types.DocumentFormatXls, true
	case mime.Is("application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"):
		return types.DocumentFormatXlsx, true
	case mime.Is("text/html"):
		return types.DocumentFormatHtml, true
	case mime.Is("text/csv"):
		return types.DocumentFormatCsv, true
	}
	for parent := mime; parent != nil; parent = parent.Parent() {
		if parent.Is("text/plain") {
			return types.DocumentFormatTxt, true
		}
	}
	return "", false
}
