// Package template provides text transformation operations for the template system.
package template

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/danielmiessler/fabric/internal/i18n"
)

// TextPlugin provides string manipulation operations
type TextPlugin struct{}

// toTitle lowercases s, then uppercases each rune that starts the string or follows a non-letter.
// Such a rune stays lowercase when a space follows it.
func toTitle(s string) string {
	lower := strings.ToLower(s)
	runes := []rune(lower)

	for i := range runes {
		if i == 0 || !unicode.IsLetter(runes[i-1]) {
			if i == len(runes)-1 || !unicode.IsSpace(runes[i+1]) {
				runes[i] = unicode.ToUpper(runes[i])
			}
		}
	}

	return string(runes)
}

// Apply executes the requested text operation on the provided value
func (p *TextPlugin) Apply(operation string, value string) (string, error) {
	if value == "" {
		return "", fmt.Errorf(i18n.T("template_text_empty_input"), operation)
	}

	switch operation {
	case "upper":
		return strings.ToUpper(value), nil

	case "lower":
		return strings.ToLower(value), nil

	case "title":
		return toTitle(value), nil

	case "trim":
		return strings.TrimSpace(value), nil

	default:
		return "", fmt.Errorf(i18n.T("template_text_unknown_operation"), operation)
	}
}
