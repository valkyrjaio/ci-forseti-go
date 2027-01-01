/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package support

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector/data"
)

// GetValueText writes a neutral value as the text that a message shows.
// The text has no spaces, and each map shows its keys in the order of their
// code points. A value that is not neutral shows as its type.
func GetValueText(value any) string {
	switch typed := value.(type) {
	case nil:
		return "null"
	case bool:
		return strconv.FormatBool(typed)
	case json.Number:
		return typed.String()
	case string:
		return getStringText(typed)
	case data.AnyOrderList:
		return GetValueText(typed.Elements)
	case []any:
		texts := make([]string, 0, len(typed))

		for _, item := range typed {
			texts = append(texts, GetValueText(item))
		}

		return "[" + strings.Join(texts, ",") + "]"
	case map[string]any:
		return getMapText(typed)
	default:
		return fmt.Sprintf("<%T>", value)
	}
}

// controlEscapes holds the short escape of each control character that has one.
var controlEscapes = map[rune]string{
	'\b': `\b`,
	'\f': `\f`,
	'\n': `\n`,
	'\r': `\r`,
	'\t': `\t`,
}

// getMapText writes a map with its keys in the order of their code points.
func getMapText(values map[string]any) string {
	texts := make([]string, 0, len(values))

	// The bytes of UTF-8 sort in the order of the code points.
	for _, key := range slices.Sorted(maps.Keys(values)) {
		texts = append(texts, getStringText(key)+":"+GetValueText(values[key]))
	}

	return "{" + strings.Join(texts, ",") + "}"
}

// getStringText writes a string with only `"`, `\` and each control character
// escaped. The encoder of the standard library also escapes U+2028 and U+2029.
func getStringText(value string) string {
	var text strings.Builder

	text.WriteByte('"')

	for _, character := range value {
		escape, hasEscape := controlEscapes[character]

		switch {
		case hasEscape:
			text.WriteString(escape)
		case character < ' ':
			fmt.Fprintf(&text, `\u%04x`, character)
		case character == '"' || character == '\\':
			text.WriteByte('\\')
			text.WriteRune(character)
		default:
			text.WriteRune(character)
		}
	}

	text.WriteByte('"')

	return text.String()
}
