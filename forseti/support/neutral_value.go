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
	"math"
	"reflect"
	"strconv"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector/data"
)

// GetNeutralValue returns a Go value as the types that a JSON file decodes to.
// A named type gives its value, such as the text of a named string. A pointer
// gives the value that it points to, and a nil pointer gives null. A nil slice is
// an empty list, and a nil map is an empty map. Any other value, such as a struct,
// stays as it is.
func GetNeutralValue(value any) any {
	switch typed := value.(type) {
	case nil, json.Number:
		return value
	case data.AnyOrderList:
		return data.AnyOrderList{Elements: getNeutralList(reflect.ValueOf(typed.Elements))}
	}

	reflected := reflect.ValueOf(value)

	switch reflected.Kind() { //nolint:exhaustive // Every other kind is no neutral data.
	case reflect.Bool:
		return reflected.Bool()
	case reflect.Slice, reflect.Array:
		return getNeutralList(reflected)
	case reflect.Map:
		return getNeutralMap(reflected)
	case reflect.Pointer:
		return getNeutralPointer(reflected)
	case reflect.Float32, reflect.Float64:
		return getNeutralFloat(reflected)
	default:
		return getNeutralText(reflected)
	}
}

func getNeutralList(list reflect.Value) []any {
	elements := make([]any, 0, list.Len())

	for index := range list.Len() {
		elements = append(elements, GetNeutralValue(list.Index(index).Interface()))
	}

	return elements
}

// getNeutralMap returns a map with the text of each key, and the map itself where
// a key is no text and no integer.
func getNeutralMap(reflected reflect.Value) any {
	neutral := make(map[string]any, reflected.Len())

	for entries := reflected.MapRange(); entries.Next(); {
		switch key := GetNeutralValue(entries.Key().Interface()).(type) {
		case string:
			neutral[key] = GetNeutralValue(entries.Value().Interface())
		case json.Number:
			neutral[key.String()] = GetNeutralValue(entries.Value().Interface())
		default:
			return reflected.Interface()
		}
	}

	return neutral
}

// getNeutralPointer returns the value that a pointer names. A pointer to a struct
// stays as it is, so that a message shows its own type.
func getNeutralPointer(reflected reflect.Value) any {
	switch {
	case reflected.IsNil():
		return nil
	case reflected.Elem().Kind() == reflect.Struct && reflected.Type() != reflect.TypeFor[*data.AnyOrderList]():
		return reflected.Interface()
	default:
		return GetNeutralValue(reflected.Elem().Interface())
	}
}

// getNeutralFloat returns the shortest number that gives the same float, and the
// float itself where JSON has no such number.
func getNeutralFloat(reflected reflect.Value) any {
	number := reflected.Float()
	if math.IsNaN(number) || math.IsInf(number, 0) {
		return reflected.Interface()
	}

	return json.Number(strconv.FormatFloat(number, 'g', -1, reflected.Type().Bits()))
}

// getNeutralText returns the value of a string or an integer, and any other value
// as it is.
func getNeutralText(reflected reflect.Value) any {
	switch {
	case reflected.Kind() == reflect.String:
		return reflected.String()
	case reflected.CanInt():
		return json.Number(strconv.FormatInt(reflected.Int(), 10))
	case reflected.CanUint():
		return json.Number(strconv.FormatUint(reflected.Uint(), 10))
	default:
		return reflected.Interface()
	}
}
