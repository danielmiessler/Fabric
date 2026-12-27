// Package template provides text transformation operations for the template system.
package template

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/danielmiessler/fabric/internal/i18n"
)

// TextPlugin provides string manipulation operations
type TextPlugin struct{}

// contractionEndings are the word parts that stay lowercase after an apostrophe,
// as in "don't" and "it's". Other parts are capitalized, as in "O'Reilly".
var contractionEndings = []string{"d", "ll", "m", "re", "s", "t", "ve"}

// numberEndings are the word parts that stay lowercase after a digit, as in "1st"
// and "1970s". Other parts are capitalized, as in "3D".
var numberEndings = []string{"nd", "rd", "s", "st", "th"}

// toTitle lowercases s, then uppercases the first rune of each word.
func toTitle(s string) string {
	runes := []rune(strings.ToLower(s))

	for i := range runes {
		if startsTitleWord(runes, i) {
			runes[i] = unicode.ToUpper(runes[i])
		}
	}

	return string(runes)
}

// startsTitleWord reports whether toTitle must capitalize the rune at index i.
func startsTitleWord(runes []rune, i int) bool {
	if i == 0 {
		return true
	}

	prev := runes[i-1]
	if isWordRune(prev) {
		return false
	}

	end := i
	for end < len(runes) && isWordRune(runes[end]) {
		end++
	}
	part := string(runes[i:end])

	switch {
	case unicode.IsDigit(prev):
		return !slices.Contains(numberEndings, part)
	case (prev == '\'' || prev == '’') && i > 1 && (isWordRune(runes[i-2]) || unicode.IsDigit(runes[i-2])):
		return !slices.Contains(contractionEndings, part)
	default:
		return true
	}
}

// isWordRune reports whether r is a letter or a mark that combines with a letter.
func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsMark(r)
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
