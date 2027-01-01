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

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures/source"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/outcome/data"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/throwable/exception"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector"
	vectordata "github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector/data"
)

// checkError gives the outcome of a consumer that returns an error.
func checkError(err error, throws *string) data.Outcome {
	vectorCase := vectordata.VectorCase{Throws: throws, Declared: true}

	return vector.NewVectorRunner(vector.NewCodeTrees(sampleSource), nil).Check(vectorCase, func(any) (any, error) {
		return nil, err
	})
}

func TestTheNamesThatAnErrorAgreesWith(t *testing.T) {
	t.Parallel()

	const shared = "ForsetiRuntimeException"

	// The name of this type has the suffix, and its message is empty.
	sample := &exception.ForsetiRuntimeError{}
	failure := errors.New("the library failed")

	tests := map[string]struct {
		err      error
		throws   string
		expected string
	}{
		"the shared name":          {sample, shared, ""},
		"the name of the type":     {sample, "ForsetiRuntimeError", "Expected `ForsetiRuntimeError`, and the operation threw `ForsetiRuntimeException`: "},
		"a wrapped error":          {fmt.Errorf("outer: %w", sample), shared, ""},
		"one of two joined errors": {errors.Join(failure, sample), shared, ""},
		"an outermost shared name": {fmt.Errorf("outer: %w", sample), "other", "Expected `other`, and the operation threw `ForsetiRuntimeException`: outer: "},
		"no shared name":           {failure, "errorString", "Expected `errorString`, and the operation threw `errorString`: the library failed"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if actual := checkError(test.err, &test.throws); actual.Message != test.expected {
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

	if actual := checkError(err, nil); actual != expected {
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

func TestEachRaiseOfAPanicCounts(t *testing.T) {
	t.Parallel()

	const (
		defect  = "The test itself failed, not the operation: "
		failure = "The operation panicked: "
	)

	tests := map[string]struct {
		source   string
		run      func()
		expected string
	}{
		// The source tree is all of this module here, so the fixtures are in it.
		"a closure of a fixture":            {"..", fixtures.NewPanicFixture(), defect + "the fixture failed"},
		"a closure of the source":           {sampleSource, source.NewPanicFixture(), failure + "the source failed"},
		"a panic that the source repeats":   {sampleSource, func() { source.RaiseAgainFixture(func() { panic("a") }) }, defect + "a"},
		"a panic of the source, repeated":   {sampleSource, func() { source.RaiseAgainFixture(source.PanicFixture) }, failure + "the source failed"},
		"a new panic of the test after one": {sampleSource, func() { source.CleanUpFixture(func() { panic("a") }) }, defect + "a"},
		"a call of the source in the test":  {sampleSource, func() { source.NewPanicFixture()() }, failure + "the source failed"},
		"a nil error of the source":         {sampleSource, source.PanicNilFixture, failure + "<nil>"},
		"a call of a fixture in the test":   {"..", func() { fixtures.NewPanicFixture()() }, defect + "the fixture failed"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			vectorCase := vectordata.VectorCase{Fails: true, Declared: true}

			actual := vector.NewVectorRunner(vector.NewCodeTrees(test.source), nil).Check(vectorCase, func(any) (any, error) {
				test.run()

				return nil, nil //nolint:nilnil // The function never returns.
			})
			if actual.Message != test.expected {
				t.Errorf("expected %q, and got %q", test.expected, actual.Message)
			}
		})
	}
}

func TestAnErrorWithANilPartIsNoPanicOfTheRunner(t *testing.T) {
	t.Parallel()

	var typedNil *source.SampleFirstErrorFixture

	expected := "The test itself failed, not the operation: the returned error holds a nil `SampleFirstErrorFixture`"
	vectorCase := vectordata.VectorCase{Fails: true, Declared: true}

	actual := vector.NewVectorRunner(vector.NewCodeTrees(sampleSource), nil).Check(vectorCase, func(any) (any, error) {
		return nil, typedNil
	})
	if actual.Message != expected {
		t.Errorf("expected %q, and got %q", expected, actual.Message)
	}

	// The nil is inside the error here, so only its method panics.
	failure := "The operation panicked: runtime error: invalid memory address or nil pointer dereference"

	if actual := checkError(source.SampleNilErrorFixture{}, nil); actual.Message != failure {
		t.Errorf("expected %q, and got %q", failure, actual.Message)
	}

	name := "other"
	expected = "Expected `other`, and the operation threw `NilPartErrorFixture`: a nil part"

	if actual := checkError(fixtures.NilPartErrorFixture{}, &name); actual.Message != expected {
		t.Errorf("expected %q, and got %q", expected, actual.Message)
	}
}

func TestTheNamesSettingReplacesTheDefault(t *testing.T) {
	t.Parallel()

	runner := vector.NewVectorRunner(vector.NewCodeTrees(sampleSource), func(err error) string {
		return "App" + support.GetErrorName(err)
	})

	tests := map[string]string{
		"AppSampleFirstErrorFixture": "",
		"SampleFirstException":       "Expected `SampleFirstException`, and the operation threw `AppSampleFirstErrorFixture`: a",
	}

	for throws, expected := range tests {
		vectorCase := vectordata.VectorCase{Throws: &throws, Declared: true}

		actual := runner.Check(vectorCase, func(any) (any, error) {
			return nil, newSampleError(t, "SampleFirstException", "a")
		})
		if actual.Message != expected {
			t.Errorf("expected %q, and got %q", expected, actual.Message)
		}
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
