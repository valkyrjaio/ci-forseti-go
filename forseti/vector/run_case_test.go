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
	"fmt"
	"strconv"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures/source"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/throwable/exception"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector/data"
)

// sampleSource is the import path of the small source tree.
const sampleSource = "github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures/source"

// listKey is the only key of the map that holds a marked list.
const listKey = "list"

// doubleError is an error that the test tree declares.
type doubleError struct{}

func (*doubleError) Error() string {
	return "the double failed"
}

// sampleObject is a value that is no neutral data.
type sampleObject struct {
	value any
}

func TestRunCaseVectors(t *testing.T) {
	t.Parallel()

	fixtures.RunHarnessVectors(t, "run-case", func(t *testing.T, harnessCase fixtures.HarnessVectorFixture) {
		t.Helper()

		if harnessCase.Input["requires"] == "exceptions" {
			t.Skip("Go returns an error, and it throws none")
		}

		script, _ := support.GetMap(harnessCase.Input["consumer"])

		outcome := newSampleRunner(t, harnessCase.Input["trees"]).Check(
			newSampleCase(harnessCase.Input),
			func(input any) (any, error) {
				return consumeScript(t, script, input)
			},
		)

		assertHarnessOutcome(t, harnessCase, outcome)
	})
}

// newSampleRunner creates a runner for the trees that a case names.
func newSampleRunner(t *testing.T, trees any) *vector.VectorRunner {
	t.Helper()

	sources := map[any]string{
		nil:    sampleSource,
		"one":  "github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector_test",
		"none": "example.com/absent",
	}

	path, isKnown := sources[trees]
	if !isKnown {
		t.Fatalf("unknown trees %v", trees)
	}

	return vector.NewVectorRunner(vector.NewCodeTrees(path), nil)
}

// newSampleCase creates the case that an input of the runner describes.
func newSampleCase(input map[string]any) data.VectorCase {
	values, _ := support.GetMap(input["case"])
	isDeclared, _ := input["declared"].(bool)
	isFailure, _ := values["fails"].(bool)
	compare := data.ComparisonExact

	if input["compare"] == "subset" {
		compare = data.ComparisonSubset
	}

	return data.VectorCase{
		ID:        "sample-case",
		Component: "sample",
		Input:     values["input"],
		Expect:    values["expect"],
		Throws:    getText(values, "throws"),
		Message:   getText(values, "message"),
		Fails:     isFailure,
		Compare:   compare,
		Declared:  isDeclared,
	}
}

// getText returns the text of a key, and nil where the map does not hold it.
func getText(values map[string]any, key string) *string {
	text, isText := values[key].(string)
	if !isText {
		return nil
	}

	return &text
}

// consumeScript does what the scripted consumer of a case says.
func consumeScript(t *testing.T, script map[string]any, input any) (any, error) {
	t.Helper()

	message, _ := script["message"].(string)

	for key, value := range script {
		if key == "message" {
			continue
		}

		text, _ := value.(string)

		err, isError := newScriptError(t, key, text, message)
		if isError {
			return nil, err
		}

		return newScriptResult(t, key, value, input), nil
	}

	t.Fatal("the consumer has no key")

	return nil, errors.New("the consumer has no key")
}

// newScriptError returns the error that a key of a scripted consumer names, and
// reports whether the key names one.
func newScriptError(t *testing.T, key string, text string, message string) (error, bool) {
	t.Helper()

	switch key {
	case "throws":
		return newSampleError(t, text, message), true
	case "throwsDouble":
		return &doubleError{}, true
	case "standardError":
		return errors.New("the library failed"), true
	case "defect":
		return exception.NewVectorDefectError(text), true
	case "unsupported":
		return vector.NewUnsupportedError(text), true
	case "wrapsDefect":
		return newWrappingError(exception.NewVectorDefectError(text)), true
	case "wrapsUnsupported":
		return newWrappingError(vector.NewUnsupportedError(text)), true
	case "wrapsThrowable":
		return fmt.Errorf("outer: %w", newSampleError(t, text, message)), true
	default:
		return nil, false
	}
}

// newScriptResult returns the value that a key of a scripted consumer names.
func newScriptResult(t *testing.T, key string, value any, input any) any {
	t.Helper()

	switch key {
	case "returns":
		return value
	case "returnsInput":
		return input
	case "returnsDecimal":
		number, _ := value.(json.Number)
		decimal, _ := number.Float64()

		return decimal
	case "returnsIntegerKeys":
		return withIntegerKeys(t, value)
	case "returnsAnyOrder":
		return vector.AnyOrder(value)
	case "returnsAnyOrderIn":
		return map[string]any{listKey: vector.AnyOrder(value)}
	case "returnsObject":
		return sampleObject{value: value}
	case "nativeErrorIn":
		raiseNativeError(value)

		return nil
	default:
		t.Fatalf("unknown consumer %q", key)

		return nil
	}
}

// raiseNativeError panics in the named tree.
func raiseNativeError(tree any) {
	if tree == "source" {
		source.PanicFixture()
	}

	panic("the test failed")
}

func withIntegerKeys(t *testing.T, value any) map[int]any {
	t.Helper()

	values, _ := support.GetMap(value)
	result := make(map[int]any, len(values))

	for key, item := range values {
		number, err := strconv.Atoi(key)
		if err != nil {
			t.Fatal(err)
		}

		result[number] = item
	}

	return result
}

func newWrappingError(cause error) error {
	return &source.SampleFirstError{
		SampleParentError: source.SampleParentError{Message: "the source failed", Cause: cause},
	}
}

// newSampleError returns the sample error of a shared name.
func newSampleError(t *testing.T, name string, message string) error {
	t.Helper()

	parent := source.SampleParentError{Message: message, Cause: nil}

	switch name {
	case "SampleFirstException":
		return &source.SampleFirstError{SampleParentError: parent}
	case "SampleSecondException":
		return &source.SampleSecondError{SampleParentError: parent}
	default:
		t.Fatalf("unknown throwable %q", name)

		return nil
	}
}
