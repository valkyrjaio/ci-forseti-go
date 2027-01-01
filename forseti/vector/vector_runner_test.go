/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package vector_test

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/outcome/data"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/throwable/exception"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector"
	vectordata "github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector/data"
)

// checkError gives the outcome of a consumer that returns an error.
func checkError(err error, throws *string, message *string) data.Outcome {
	vectorCase := vectordata.VectorCase{Throws: throws, Message: message, Declared: true}

	return vector.NewVectorRunner(vector.NewCodeTrees(sampleSource), nil).Check(vectorCase, func(any) (any, error) {
		return nil, err
	})
}

func TestTheNamesThatAnErrorAgreesWith(t *testing.T) {
	t.Parallel()

	const shared = "doubleException"

	double := &doubleError{}
	failure := errors.New("the library failed")

	tests := map[string]struct {
		err      error
		throws   string
		expected string
	}{
		"the shared name":          {double, shared, ""},
		"the name of the type":     {double, "doubleError", "Expected `doubleError`, and the operation threw `doubleException`: the double failed"},
		"a wrapped error":          {fmt.Errorf("outer: %w", double), shared, ""},
		"one of two joined errors": {errors.Join(failure, double), shared, ""},
		"an outermost shared name": {fmt.Errorf("outer: %w", double), "other", "Expected `other`, and the operation threw `doubleException`: outer: the double failed"},
		"no shared name":           {failure, "errorString", "Expected `errorString`, and the operation threw `errorString`: the library failed"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if actual := checkError(test.err, &test.throws, nil); actual.Message != test.expected {
				t.Errorf("expected %q, and got %q", test.expected, actual.Message)
			}
		})
	}
}

func TestADefectThatAJoinedErrorHoldsIsADefect(t *testing.T) {
	t.Parallel()

	err := errors.Join(vector.NewUnsupportedError("a"), exception.NewVectorDefectError("b"))
	expected := data.Outcome{
		Status:  data.OutcomeStatusDefect,
		Message: "The test itself failed, not the operation: b",
	}

	if actual := checkError(err, nil, nil); actual != expected {
		t.Errorf("expected %v, and got %v", expected, actual)
	}
}

func TestAPanicWithAnErrorOfForsetiKeepsItsMeaning(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		value    any
		expected data.Outcome
	}{
		"a defect":      {exception.NewVectorDefectError("a"), data.Outcome{Status: data.OutcomeStatusDefect, Message: "The test itself failed, not the operation: a"}},
		"a failure":     {exception.NewVectorFailureError("a"), data.Outcome{Status: data.OutcomeStatusFailure, Message: "a"}},
		"another error": {errors.New("a"), data.Outcome{Status: data.OutcomeStatusDefect, Message: "The test itself failed, not the operation: a"}},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			vectorCase := vectordata.VectorCase{Fails: true, Declared: true}

			actual := vector.NewVectorRunner(vector.NewCodeTrees(sampleSource), nil).Check(vectorCase, func(any) (any, error) {
				panic(test.value)
			})
			if actual != test.expected {
				t.Errorf("expected %v, and got %v", test.expected, actual)
			}
		})
	}
}

func TestOnlyAListHasNoOrder(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		value    any
		expected any
	}{
		"a list":     {[]string{"a"}, vectordata.AnyOrderList{Elements: []any{"a"}}},
		"a nil list": {[]string(nil), vectordata.AnyOrderList{Elements: []any{}}},
		"a map":      {map[string]int{"a": 1}, map[string]int{"a": 1}},
		"null":       {nil, nil},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if actual := vector.AnyOrder(test.value); !reflect.DeepEqual(test.expected, actual) {
				t.Errorf("expected %#v, and got %#v", test.expected, actual)
			}
		})
	}
}
