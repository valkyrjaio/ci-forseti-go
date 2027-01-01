/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package support

import (
	"maps"
	"slices"
)

// GetMap returns a decoded value as a map, and reports whether it is one. An
// empty list is an empty map, because some languages have one type for both.
func GetMap(value any) (map[string]any, bool) {
	if list, isList := value.([]any); isList && len(list) == 0 {
		return map[string]any{}, true
	}

	data, isMap := value.(map[string]any)

	return data, isMap
}

// GetList returns a decoded value as a list, and reports whether it is one. An
// empty map is an empty list, because some languages have one type for both.
func GetList(value any) ([]any, bool) {
	if data, isMap := value.(map[string]any); isMap && len(data) == 0 {
		return []any{}, true
	}

	list, isList := value.([]any)

	return list, isList
}

// GetStrings returns a decoded value as a list of strings, and reports whether
// it is one.
func GetStrings(value any) ([]string, bool) {
	list, isList := GetList(value)
	if !isList {
		return nil, false
	}

	values := make([]string, 0, len(list))

	for _, item := range list {
		text, isString := item.(string)
		if !isString {
			return nil, false
		}

		values = append(values, text)
	}

	return values, true
}

// GetUnknownKey returns the first key, in order, that a map holds and a list of
// known keys does not. It returns an empty text and false where there is none.
func GetUnknownKey(data map[string]any, known []string) (string, bool) {
	for _, key := range slices.Sorted(maps.Keys(data)) {
		if !slices.Contains(known, key) {
			return key, true
		}
	}

	return "", false
}
