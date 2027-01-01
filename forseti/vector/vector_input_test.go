/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package vector_test

import (
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strconv"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector"
)

func TestReadInputVectors(t *testing.T) {
	t.Parallel()

	fixtures.RunHarnessVectors(t, "read-input", func(t *testing.T, harnessCase fixtures.HarnessVectorFixture) {
		t.Helper()

		name, _ := harnessCase.Input["read"].(string)

		result, err := readValue(t, name, harnessCase.Input)
		if err != nil {
			fixtures.AssertHarnessDefect(t, harnessCase, err)

			return
		}

		if harnessCase.Expect["status"] != "pass" {
			t.Fatalf("expected the status %v, and the read gave %v", harnessCase.Expect["status"], result)
		}

		if expected := harnessCase.Expect["result"]; !reflect.DeepEqual(expected, result) {
			t.Errorf("expected %#v, and got %#v", expected, result)
		}
	})
}

// readValue reads the value of a case with the named operation.
func readValue(t *testing.T, name string, input map[string]any) (any, error) {
	t.Helper()

	value := input["value"]

	switch name {
	case "name":
		names, _ := support.GetMap(input["names"])

		return vector.ReadName(value, names)
	case "optional":
		of, _ := input["of"].(string)

		read, err := vector.ReadOptional(value, func(value any) (any, error) {
			return readPlainValue(t, of, value)
		})
		if read == nil {
			return nil, err
		}

		return *read, err
	default:
		return readPlainValue(t, name, value)
	}
}

// readPlainValue reads a value with an operation that takes nothing else, and
// returns a number as the vector writes it.
func readPlainValue(t *testing.T, name string, value any) (any, error) {
	t.Helper()

	switch name {
	case "map":
		return vector.ReadMap(value)
	case "list":
		return vector.ReadList(value)
	case "string":
		return vector.ReadString(value)
	case "integer":
		integer, err := vector.ReadInteger(value)

		return json.Number(strconv.Itoa(integer)), err
	case "number":
		number, err := vector.ReadNumber(value)

		return json.Number(strconv.FormatFloat(number, 'f', -1, 64)), err
	case "boolean":
		return vector.ReadBoolean(value)
	default:
		return nil, errors.New("unknown read " + name)
	}
}

func TestEachReadButTheOptionalOneReportsANull(t *testing.T) {
	t.Parallel()

	tests := map[string]error{
		"a map":      getNullError(vector.ReadMap),
		"a list":     getNullError(vector.ReadList),
		"a string":   getNullError(vector.ReadString),
		"an integer": getNullError(vector.ReadInteger),
		"a number":   getNullError(vector.ReadNumber),
		"a boolean":  getNullError(vector.ReadBoolean),
	}

	for expected, err := range tests {
		fixtures.AssertErrorFixture(t, err, "The test reads "+expected+", and the vector holds null")
	}

	_, err := vector.ReadName(nil, map[string]int{"": 1})

	fixtures.AssertErrorFixture(t, err, "The test reads a string, and the vector holds null")
}

// getNullError returns the error of a read for null, which is also the value of a
// key that the input does not hold.
func getNullError[T any](read func(value any) (T, error)) error {
	_, err := read(nil)

	return err
}

func TestReadIntegerKeepsEachValueThatAnIntHolds(t *testing.T) {
	t.Parallel()

	tests := map[string]int{
		"-3.0":                   -3,
		"1e3":                    1000,
		"9007199254740993":       9007199254740993,
		"9007199254740993.0":     9007199254740993,
		"9007199254740993e0":     9007199254740993,
		"9223372036854775807.0":  math.MaxInt,
		"-0":                     0,
		"9223372036854775807":    math.MaxInt,
		"-9223372036854775808":   math.MinInt,
		"-9223372036854775808.0": math.MinInt,
	}

	for text, expected := range tests {
		actual, err := vector.ReadInteger(json.Number(text))
		if err != nil {
			t.Fatal(err)
		}

		if actual != expected {
			t.Errorf("expected %d, and got %d", expected, actual)
		}
	}
}

func TestReadIntegerReportsANumberThatNoIntHolds(t *testing.T) {
	t.Parallel()

	for _, text := range []string{"9223372036854775808", "-9223372036854775809", "9223372036854775808.0", "-9223372036854777856.0", "9007199254740992.5", "9223372036854775807.5", "1e-400", "1e300", "-1e300", "1e999", "1e9999999999"} {
		_, err := vector.ReadInteger(json.Number(text))

		fixtures.AssertErrorFixture(t, err, "The test reads an integer, and the vector holds "+text)
	}
}

func TestReadNumberReportsANumberThatNoFloatHolds(t *testing.T) {
	t.Parallel()

	_, err := vector.ReadNumber(json.Number("1e999"))

	fixtures.AssertErrorFixture(t, err, "The test reads a number, and the vector holds 1e999")
}

func TestReadNameGivesAZeroValueThatTheTestMaps(t *testing.T) {
	t.Parallel()

	actual, err := vector.ReadName("NONE", map[string]int{"NONE": 0})
	if err != nil || actual != 0 {
		t.Errorf("expected 0 and no error, and got %d and %v", actual, err)
	}
}

func TestReadOptionalDoesNotReadANull(t *testing.T) {
	t.Parallel()

	actual, err := vector.ReadOptional(nil, func(any) (string, error) {
		t.Error("the read ran for null")

		return "", nil
	})
	if err != nil || actual != nil {
		t.Errorf("expected nil and no error, and got %v and %v", actual, err)
	}
}
