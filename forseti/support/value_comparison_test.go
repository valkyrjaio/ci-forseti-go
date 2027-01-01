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
	"reflect"
	"strings"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector/data"
)

// decode returns the value of a JSON text, with each number as the text writes it.
func decode(t *testing.T, text string) any {
	t.Helper()

	var value any

	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()

	err := decoder.Decode(&value)
	if err != nil {
		t.Fatal(err)
	}

	return value
}

// markList returns a marked list of Go values.
func markList(elements ...any) data.AnyOrderList {
	return data.AnyOrderList{Elements: elements}
}

//nolint:goconst // A table shows each value in its place.
func TestIsEqualValue(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		expected string
		actual   any
	}{
		"null":                          {`null`, nil},
		"a string":                      {`"a"`, "a"},
		"an integer and a float":        {`1`, 1.0},
		"a float and an integer":        {`1.0`, 1},
		"a decimal":                     {`0.1`, 0.1},
		"another spelling":              {`1E+3`, 1000},
		"a large integer":               {`9007199254740993`, 9007199254740993},
		"a number too large to read":    {`1e99999999999`, json.Number("1e99999999999")},
		"a number in a list":            {`[1]`, []float64{1}},
		"an empty list":                 {`[]`, []string{}},
		"an empty map and a list":       {`{}`, []string{}},
		"an empty list and a map":       {`[]`, map[string]int{}},
		"the keys of a map":             {`{"a": 1, "b": {"c": null}}`, map[string]any{"b": map[string]any{"c": nil}, "a": 1}},
		"a marked list":                 {`[1, 2, 1]`, markList(2, 1, 1)},
		"an empty marked list":          {`[]`, markList()},
		"a marked list in a marked one": {`[[1, 2], [3]]`, markList([]int{3}, markList(2, 1))},
		"a marked list in a map":        {`{"a": [1, 2]}`, map[string]any{"a": markList(2, 1)}},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if !support.IsEqualValue(decode(t, test.expected), support.GetNeutralValue(test.actual)) {
				t.Errorf("expected %#v to equal %s", test.actual, test.expected)
			}
		})
	}
}

//nolint:goconst // A table shows each value in its place.
func TestIsEqualValueTellsOtherValuesApart(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		expected string
		actual   any
	}{
		"null and false":                   {`null`, false},
		"null and an empty list":           {`null`, []string{}},
		"null and an object":               {`null`, fixtures.ObjectFixture{Value: 1}},
		"an empty list and null":           {`[]`, nil},
		"an empty map and null":            {`{}`, nil},
		"an empty text and null":           {`""`, nil},
		"false and zero":                   {`false`, 0},
		"a number and its text":            {`1`, "1"},
		"a text and its number":            {`"1"`, 1},
		"a number and a boolean":           {`1`, true},
		"an integer and a decimal":         {`1`, 1.5},
		"two decimals":                     {`0.08`, 0.09},
		"two large integers":               {`9007199254740993`, 9007199254740992},
		"a fraction of a large number":     {`18446744073709551616`, json.Number("18446744073709551615.5")},
		"a number too large to read":       {`1e99999999999`, 1},
		"a number and one too large":       {`1`, json.Number("1e99999999999")},
		"the order of a list":              {`[1, 2]`, []int{2, 1}},
		"an extra element":                 {`[1]`, []int{1, 2}},
		"an extra key":                     {`{"a": 1}`, map[string]int{"a": 1, "b": 2}},
		"another key":                      {`{"a": null}`, map[string]any{"b": nil}},
		"another value of a key":           {`{"a": 1}`, map[string]int{"a": 2}},
		"a list and a map":                 {`[1]`, map[string]int{"0": 1}},
		"a map and an object":              {`{"Value": 1}`, fixtures.ObjectFixture{Value: 1}},
		"an empty map and an object":       {`{}`, struct{}{}},
		"null and a marked list":           {`null`, markList()},
		"a map and a marked list":          {`{"a": 1}`, markList(1)},
		"a marked list with another count": {`[1, 1, 2]`, markList(1, 2, 2)},
		"a marked list with more elements": {`[1]`, markList(1, 1)},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if support.IsEqualValue(decode(t, test.expected), support.GetNeutralValue(test.actual)) {
				t.Errorf("expected %#v not to equal %s", test.actual, test.expected)
			}
		})
	}
}

func TestIsEqualValueDoesNotChangeAMarkedList(t *testing.T) {
	t.Parallel()

	actual := markList(json.Number("2"), json.Number("1"))

	support.IsEqualValue(decode(t, `[1, 2]`), actual)

	if expected := markList(json.Number("2"), json.Number("1")); !reflect.DeepEqual(expected, actual) {
		t.Errorf("expected %v, and got %v", expected, actual)
	}
}

//nolint:goconst // A table shows each value in its place.
func TestGetSubset(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		expected string
		actual   string
		subset   string
	}{
		"a key that the map does not list": {`{"a": {"b": 1}}`, `{"a": {"b": 2, "c": 3}, "d": 4}`, `{"a": {"b": 2}}`},
		"a missing key":                    {`{"a": null, "b": 1}`, `{"b": null}`, `{"b": null}`},
		"a list":                           {`{"a": [1]}`, `{"a": [1, 2]}`, `{"a": [1, 2]}`},
		"a map inside a list":              {`[{"a": 1}]`, `[{"a": 1, "b": 2}]`, `[{"a": 1, "b": 2}]`},
		"an empty map":                     {`{"a": {}}`, `{"a": {"b": 1}}`, `{"a": {"b": 1}}`},
		"a list where a map is expected":   {`{"1": 2}`, `[1, 2]`, `[1, 2]`},
		"a result that is no map":          {`{"a": 1}`, `null`, `null`},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			actual := support.GetSubset(decode(t, test.expected), decode(t, test.actual))

			if expected := decode(t, test.subset); !reflect.DeepEqual(expected, actual) {
				t.Errorf("expected %v, and got %v", expected, actual)
			}
		})
	}
}
