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
	"slices"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector/data"
)

// IsEqualValue reports whether a neutral value has the value that a case expects.
func IsEqualValue(expected any, actual any) bool {
	if list, isAnyOrder := actual.(data.AnyOrderList); isAnyOrder {
		return isEqualInAnyOrder(expected, list.Elements)
	}

	switch typed := expected.(type) {
	case map[string]any:
		values, isMap := GetMap(actual)

		return isMap && isEqualMap(typed, values)
	case []any:
		elements, isList := GetList(actual)

		return isList && slices.EqualFunc(typed, elements, IsEqualValue)
	case json.Number:
		number, isNumber := actual.(json.Number)

		return isNumber && isEqualNumber(typed, number)
	default:
		return expected == actual
	}
}

// GetSubset drops each key of a neutral value that the expected map does not list,
// in each map inside a map. A list and an empty map stay in full.
func GetSubset(expected any, actual any) any {
	listed, isExpectedMap := expected.(map[string]any)
	values, isActualMap := actual.(map[string]any)

	if !isExpectedMap || !isActualMap || len(listed) == 0 {
		return actual
	}

	subset := make(map[string]any, len(listed))

	for key, value := range values {
		if item, isListed := listed[key]; isListed {
			subset[key] = GetSubset(item, value)
		}
	}

	return subset
}

func isEqualMap(expected map[string]any, actual map[string]any) bool {
	if len(expected) != len(actual) {
		return false
	}

	for key, item := range expected {
		value, isPresent := actual[key]
		if !isPresent || !IsEqualValue(item, value) {
			return false
		}
	}

	return true
}

// isEqualNumber reports whether two numbers have one value, so 1 equals 1.0.
func isEqualNumber(expected json.Number, actual json.Number) bool {
	first, isFirstRead := GetNumber(expected)
	second, isSecondRead := GetNumber(actual)

	if !isFirstRead || !isSecondRead {
		return expected == actual
	}

	return first.Cmp(second) == 0
}

// isEqualInAnyOrder reports whether a list holds each expected element as often as
// the expected list does. Each expected element takes the first equal one, so a
// test marks each list inside a marked list, or none.
func isEqualInAnyOrder(expected any, actual []any) bool {
	elements, isList := GetList(expected)
	if !isList || len(elements) != len(actual) {
		return false
	}

	remaining := slices.Clone(actual)

	for _, element := range elements {
		index := slices.IndexFunc(remaining, func(candidate any) bool {
			return IsEqualValue(element, candidate)
		})
		if index < 0 {
			return false
		}

		remaining = slices.Delete(remaining, index, index+1)
	}

	return true
}
