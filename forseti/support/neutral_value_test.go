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
	"math"
	"reflect"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector/data"
)

//nolint:goconst // A table shows each value in its place.
func TestGetNeutralValue(t *testing.T) {
	t.Parallel()

	text := "a"
	list := []int{1}
	textPointer := &text
	object := &fixtures.ObjectFixture{Value: 1}
	objectKeys := map[fixtures.ObjectFixture]int{{Value: 1}: 1}

	tests := map[string]struct {
		value    any
		expected any
	}{
		"null":                        {nil, nil},
		"a number of a vector":        {json.Number("1.0"), json.Number("1.0")},
		"a boolean":                   {true, true},
		"a string":                    {"a", "a"},
		"a named string":              {fixtures.NamedTextFixture("a"), "a"},
		"an int":                      {-1, json.Number("-1")},
		"a uint8":                     {uint8(7), json.Number("7")},
		"the largest uint64":          {uint64(math.MaxUint64), json.Number("18446744073709551615")},
		"a float64":                   {0.1, json.Number("0.1")},
		"a whole float64":             {1.0, json.Number("1")},
		"a large whole float64":       {1234567.0, json.Number("1234567")},
		"a float32":                   {float32(0.1), json.Number("0.1")},
		"a slice":                     {[]string{"a"}, []any{"a"}},
		"an array":                    {[1]int{1}, []any{json.Number("1")}},
		"a nil slice":                 {[]string(nil), []any{}},
		"a slice of slices":           {[]any{[]int{1}, nil}, []any{[]any{json.Number("1")}, nil}},
		"a map":                       {map[string]int{"a": 1}, map[string]any{"a": json.Number("1")}},
		"a nil map":                   {map[string]int(nil), map[string]any{}},
		"a map with named keys":       {map[fixtures.NamedTextFixture]any{"a": nil}, map[string]any{"a": nil}},
		"a map with integer keys":     {map[int]string{7: "a"}, map[string]any{"7": "a"}},
		"a map with keys of any type": {map[any]any{"a": 1, 2: "b"}, map[string]any{"a": json.Number("1"), "2": "b"}},
		"a pointer":                   {textPointer, "a"},
		"a pointer to a pointer":      {&textPointer, "a"},
		"a pointer to a slice":        {&list, []any{json.Number("1")}},
		"a nil pointer":               {(*string)(nil), nil},
		"a nil pointer to a struct":   {(*fixtures.ObjectFixture)(nil), nil},
		"a struct":                    {fixtures.ObjectFixture{Value: 1}, fixtures.ObjectFixture{Value: 1}},
		"a struct in a slice":         {[]fixtures.ObjectFixture{{Value: 1}}, []any{fixtures.ObjectFixture{Value: 1}}},
		"a pointer to a struct":       {object, object},
		"a map with unsigned keys":    {map[uint8]string{7: "a"}, map[string]any{"7": "a"}},
		"a map with decimal keys":     {map[float64]int{1.5: 1}, map[float64]int{1.5: 1}},
		"a map with a null key":       {map[any]int{nil: 1}, map[any]int{nil: 1}},
		"a map with two equal keys":   {map[any]int{"1": 1, 1: 2}, map[any]int{"1": 1, 1: 2}},
		"a map with other keys":       {objectKeys, objectKeys},
		"infinity":                    {math.Inf(1), math.Inf(1)},
		"a marked list": {
			data.AnyOrderList{Elements: []any{1, data.AnyOrderList{Elements: []any{2}}}},
			data.AnyOrderList{Elements: []any{json.Number("1"), data.AnyOrderList{Elements: []any{json.Number("2")}}}},
		},
		"a pointer to a marked list": {&data.AnyOrderList{Elements: nil}, data.AnyOrderList{Elements: []any{}}},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if actual := support.GetNeutralValue(test.value); !reflect.DeepEqual(test.expected, actual) {
				t.Errorf("expected %#v, and got %#v", test.expected, actual)
			}
		})
	}
}

func TestGetNeutralValueKeepsANumberThatJSONCannotHold(t *testing.T) {
	t.Parallel()

	actual, isFloat := support.GetNeutralValue(math.NaN()).(float64)
	if !isFloat || !math.IsNaN(actual) {
		t.Errorf("expected NaN, and got %v", actual)
	}
}
