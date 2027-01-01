/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package vector

import (
	"errors"
	"fmt"
	"reflect"
	"runtime"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/outcome/data"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/throwable/exception"
	vectordata "github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector/data"
)

// maximumFrames is the number of frames to read of a panic. The frame that raised
// it is one of the first.
const maximumFrames = 1024

type VectorConsumer func(input any) (any, error)

type VectorRunner struct {
	trees *CodeTrees

	// getName returns the shared name of one error, or an empty text where it has none.
	getName func(err error) string
}

type vectorPanic struct {
	value any

	// frames holds the frames of the function that recovered it, the innermost first.
	frames []runtime.Frame
}

// NewVectorRunner creates a runner. The trees tell a panic of the test from one
// of the port. getName returns the shared name of one error, or an empty text, and
// nil stands for support.GetSharedErrorName.
func NewVectorRunner(trees *CodeTrees, getName func(err error) string) *VectorRunner {
	if getName == nil {
		getName = support.GetSharedErrorName
	}

	return &VectorRunner{trees: trees, getName: getName}
}

// AnyOrder marks a list whose order does not count. It returns a value that is no
// list unchanged.
func AnyOrder(value any) any {
	elements, isList := support.GetNeutralValue(value).([]any)
	if !isList {
		return value
	}

	return vectordata.AnyOrderList{Elements: elements}
}

// NewUnsupportedError builds the error for an operation that the port lacks.
func NewUnsupportedError(reason string) error {
	return exception.NewVectorFailureError("This port does not implement the operation: " + reason)
}

// Check checks one case against the code of the port. The consumer calls that code
// with the input, and returns the projected result.
func (r *VectorRunner) Check(vectorCase vectordata.VectorCase, consumer VectorConsumer) data.Outcome {
	outcome := r.getOutcome(vectorCase, consumer)

	if vectorCase.Declared || outcome.Status != data.OutcomeStatusFailure {
		return outcome
	}

	return data.Outcome{
		Status: data.OutcomeStatusGap,
		Message: "Gap: parity.json does not declare the component `" + vectorCase.Component + "`. " +
			outcome.Message,
	}
}

func (r *VectorRunner) getOutcome(vectorCase vectordata.VectorCase, consumer VectorConsumer) data.Outcome {
	outcome, raised := catchPanic(func() data.Outcome {
		result, err := consumer(vectorCase.Input)
		// A method of the error can panic too, so the comparison runs here.
		if err != nil {
			return r.getOutcomeOfError(vectorCase, err)
		}

		return getOutcomeOfResult(vectorCase, support.GetNeutralValue(result))
	})
	if raised != nil {
		return r.getOutcomeOfPanic(raised)
	}

	return outcome
}

// catchPanic calls a function, and returns the panic that it raised.
func catchPanic(run func() data.Outcome) (outcome data.Outcome, raised *vectorPanic) {
	defer func() {
		value := recover()
		if value != nil {
			raised = &vectorPanic{value: value, frames: getFrames()}
		}
	}()

	return run(), nil
}

// getFrames returns the frames of the running function. Those of a panic are still
// there while a deferred function recovers it.
func getFrames() []runtime.Frame {
	counters := make([]uintptr, maximumFrames)
	iterator := runtime.CallersFrames(counters[:runtime.Callers(1, counters)])
	frames := []runtime.Frame{}

	for {
		frame, hasMore := iterator.Next()
		frames = append(frames, frame)

		if !hasMore {
			return frames
		}
	}
}

func getOutcomeOfResult(vectorCase vectordata.VectorCase, result any) data.Outcome {
	switch {
	case vectorCase.Throws != nil:
		return newFailure(
			"Expected `" + *vectorCase.Throws + "`, and the operation returned " + support.GetValueText(result),
		)
	case vectorCase.Fails:
		return newFailure("Expected the operation to fail, and it returned " + support.GetValueText(result))
	}

	if vectorCase.Compare == vectordata.ComparisonSubset {
		result = support.GetSubset(vectorCase.Expect, result)
	}

	if support.IsEqualValue(vectorCase.Expect, result) {
		return data.Outcome{Status: data.OutcomeStatusPass}
	}

	return newFailure(
		"Expected: " + support.GetValueText(vectorCase.Expect) + ". Actual: " + support.GetValueText(result),
	)
}

// getOutcomeOfPanic never lets a panic satisfy a case, because an operation that
// must fail returns an error.
func (r *VectorRunner) getOutcomeOfPanic(raised *vectorPanic) data.Outcome {
	err, isError := raised.value.(error)
	if isError && !isNilError(err) {
		outcome, isFinal := getFinalOutcome(err)
		if isFinal {
			return outcome
		}
	}

	reason := fmt.Sprint(raised.value)

	if r.isRaisedByTests(raised.frames) {
		return newDefect(reason)
	}

	return newFailure("The operation panicked: " + reason)
}

// isRaisedByTests reports whether the tests raised one of the panics on a stack. A
// deferred function can raise a panic again, or raise a new one.
func (r *VectorRunner) isRaisedByTests(frames []runtime.Frame) bool {
	for index, frame := range frames {
		if frame.Function == "runtime.gopanic" && r.trees.IsRaisedByTests(frames[index:]) {
			return true
		}
	}

	return false
}

func (r *VectorRunner) getOutcomeOfError(vectorCase vectordata.VectorCase, err error) data.Outcome {
	if isNilError(err) {
		return newDefect("the returned error holds a nil `" + support.GetErrorName(err) + "`")
	}

	outcome, isFinal := getFinalOutcome(err)

	switch {
	case isFinal:
		return outcome
	case vectorCase.Fails:
		return data.Outcome{Status: data.OutcomeStatusPass}
	case vectorCase.Throws == nil:
		return newFailure("The operation threw " + r.describe(err))
	default:
		return r.compareError(*vectorCase.Throws, vectorCase.Message, err)
	}
}

// compareError compares the name and the message of the outermost error that has
// the expected name.
func (r *VectorRunner) compareError(name string, message *string, err error) data.Outcome {
	for _, cause := range getChain(err) {
		if r.getName(cause) != name {
			continue
		}

		if message == nil || *message == cause.Error() {
			return data.Outcome{Status: data.OutcomeStatusPass}
		}

		return newFailure(
			"Expected the message " + support.GetValueText(*message) +
				", and the operation threw the message " + support.GetValueText(cause.Error()),
		)
	}

	return newFailure("Expected `" + name + "`, and the operation threw " + r.describe(err))
}

// describe writes the name and the message of an error.
func (r *VectorRunner) describe(err error) string {
	return "`" + r.getOutermostName(err) + "`: " + err.Error()
}

// getOutermostName returns the first shared name of an error and its causes, or
// the name of its type where there is none.
func (r *VectorRunner) getOutermostName(err error) string {
	for _, cause := range getChain(err) {
		if name := r.getName(cause); name != "" {
			return name
		}
	}

	return support.GetErrorName(err)
}

// isNilError reports whether an error holds a nil pointer. Such an error is not
// nil, so it would satisfy a case that fails, and a call of its method can panic.
func isNilError(err error) bool {
	value := reflect.ValueOf(err)

	return value.Kind() == reflect.Pointer && value.IsNil()
}

// getFinalOutcome returns the outcome of an error that is no result of the
// operation, and reports whether the error is one.
func getFinalOutcome(err error) (data.Outcome, bool) {
	if defect, isDefect := errors.AsType[*exception.VectorDefectError](err); isDefect {
		return newDefect(defect.Error()), true
	}

	if failure, isFailure := errors.AsType[*exception.VectorFailureError](err); isFailure {
		return newFailure(failure.Error()), true
	}

	return data.Outcome{}, false
}

// getChain returns an error and each error that it wraps, the outermost first.
func getChain(err error) []error {
	chain := []error{err}

	switch typed := err.(type) { //nolint:errorlint // The walk reads each error of the chain itself.
	case interface{ Unwrap() []error }:
		for _, cause := range typed.Unwrap() {
			if cause != nil {
				chain = append(chain, getChain(cause)...)
			}
		}
	case interface{ Unwrap() error }:
		cause := typed.Unwrap()
		if cause != nil {
			chain = append(chain, getChain(cause)...)
		}
	}

	return chain
}

func newDefect(reason string) data.Outcome {
	return data.Outcome{
		Status:  data.OutcomeStatusDefect,
		Message: "The test itself failed, not the operation: " + reason,
	}
}
