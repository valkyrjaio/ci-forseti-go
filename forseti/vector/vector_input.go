/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package vector

import (
	"encoding/json"
	"errors"
	"math"
	"strconv"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/throwable/exception"
)

// ReadMap reads a map.
func ReadMap(value any) (map[string]any, error) {
	data, isMap := support.GetMap(value)
	if !isMap {
		return nil, newTypeError("a map", value)
	}

	return data, nil
}

// ReadList reads a list.
func ReadList(value any) ([]any, error) {
	list, isList := support.GetList(value)
	if !isList {
		return nil, newTypeError("a list", value)
	}

	return list, nil
}

// ReadString reads a string.
func ReadString(value any) (string, error) {
	text, isString := value.(string)
	if !isString {
		return "", newTypeError("a string", value)
	}

	return text, nil
}

// ReadInteger reads a whole number that an int can hold.
func ReadInteger(value any) (int, error) {
	number, isNumber := value.(json.Number)
	if !isNumber {
		return 0, newTypeError("an integer", value)
	}

	// A float64 does not hold every large integer, so the text goes first.
	integer, err := strconv.Atoi(number.String())
	if err == nil {
		return integer, nil
	}

	// A float64 can round a number below the minimum to the minimum.
	if errors.Is(err, strconv.ErrRange) {
		return 0, newTypeError("an integer", value)
	}

	// A conversion of a number that no int can hold gives another number.
	decimal, err := number.Float64()
	if err != nil || decimal != math.Trunc(decimal) || decimal < math.MinInt || decimal >= -math.MinInt {
		return 0, newTypeError("an integer", value)
	}

	return int(decimal), nil
}

// ReadNumber reads a number. Read a large whole number with ReadInteger, because
// a float64 does not hold every one.
func ReadNumber(value any) (float64, error) {
	number, isNumber := value.(json.Number)
	if !isNumber {
		return 0, newTypeError("a number", value)
	}

	decimal, err := number.Float64()
	if err != nil {
		return 0, newTypeError("a number", value)
	}

	return decimal, nil
}

// ReadBoolean reads a boolean.
func ReadBoolean(value any) (bool, error) {
	boolean, isBoolean := value.(bool)
	if !isBoolean {
		return false, newTypeError("a boolean", value)
	}

	return boolean, nil
}

// ReadName reads a canonical name, and returns the value that the test maps to it.
func ReadName[T any](value any, names map[string]T) (T, error) {
	name, err := ReadString(value)
	if err != nil {
		return *new(T), err
	}

	mapped, isMapped := names[name]
	if !isMapped {
		return *new(T), exception.NewVectorDefectError("The test maps nothing to the name `" + name + "`")
	}

	return mapped, nil
}

// ReadOptional reads a value that can be null with another read, and returns nil
// for null. A key that a map does not hold gives null too.
func ReadOptional[T any](value any, read func(value any) (T, error)) (*T, error) {
	if value == nil {
		return nil, nil //nolint:nilnil // A null is a valid value here, and it is no error.
	}

	result, err := read(value)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// newTypeError builds the error for a value of another type than the test reads.
func newTypeError(name string, value any) error {
	return exception.NewVectorDefectError(
		"The test reads " + name + ", and the vector holds " + support.GetValueText(value),
	)
}
