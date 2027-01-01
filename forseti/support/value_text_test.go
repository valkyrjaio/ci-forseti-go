/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package support_test

import (
	"encoding/json"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
)

//nolint:goconst // A table shows each value in its place.
func TestGetValueText(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		value    any
		expected string
	}{
		"null":               {nil, `null`},
		"a boolean":          {true, `true`},
		"a number":           {json.Number("1.0"), `1.0`},
		"an empty list":      {[]any{}, `[]`},
		"an empty map":       {map[string]any{}, `{}`},
		"a list":             {[]any{json.Number("1"), "a", nil}, `[1,"a",null]`},
		"the order of keys":  {map[string]any{"é": false, "a\"": []any{}, "Z": "z"}, `{"Z":"z","a\"":[],"é":false}`},
		"the escapes":        {"\"\\/<&>\b\f\n\r\t\x00\x1f", `"\"\\/<&>\b\f\n\r\t\u0000\u001f"`},
		"no other escape":    {"é\u2028\u2029\x7f", "\"é\u2028\u2029\x7f\""},
		"a marked list":      {markList("b", "a"), `["b","a"]`},
		"not a neutral type": {struct{}{}, `<struct {}>`},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if actual := support.GetValueText(test.value); actual != test.expected {
				t.Errorf("expected %s, and got %s", test.expected, actual)
			}
		})
	}
}
