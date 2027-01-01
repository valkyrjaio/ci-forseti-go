/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package vector_test

import (
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/throwable/exception"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector/data"
)

// scriptedObject is the object that the steps of a case run on.
type scriptedObject struct {
	t       *testing.T
	runner  *vector.VectorRunner
	totals  map[string]int
	objects map[string]*fixtures.ObjectFixture
}

func TestRunStepsVectors(t *testing.T) {
	t.Parallel()

	fixtures.RunHarnessVectors(t, "run-steps", func(t *testing.T, harnessCase fixtures.HarnessVectorFixture) {
		t.Helper()

		object := &scriptedObject{
			t:       t,
			runner:  newSampleRunner(t, nil),
			totals:  map[string]int{},
			objects: map[string]*fixtures.ObjectFixture{},
		}

		outcome := object.runner.Check(newSampleCase(harnessCase.Input), func(input any) (any, error) {
			values, err := vector.ReadMap(input)
			if err != nil {
				return nil, err
			}

			return object.runner.RunSteps(values["steps"], object.call, object.project)
		})

		assertHarnessOutcome(t, harnessCase, outcome)
	})
}

func (o *scriptedObject) call(step data.VectorStep) (any, error) {
	switch step.Call {
	case "add":
		number, err := vector.ReadInteger(step.GetArgument(0))
		o.totals[step.On] += number

		return nil, err
	case "total":
		return o.totals[step.On], nil
	case "rejected":
		return nil, nil //nolint:nilnil // The call returns nothing.
	case "unsupported":
		return nil, vector.NewUnsupportedError("no greeter")
	case "nativeError":
		panic("the test failed")
	case "nested":
		return nil, o.runner.RunNestedSteps(step.GetArgument(0), func(nested data.VectorStep) (any, error) {
			if nested.On == "" {
				nested.On = step.On
			}

			return o.call(nested)
		})
	default:
		return o.callWithText(step)
	}
}

// callWithText runs a call whose argument is a text.
func (o *scriptedObject) callWithText(step data.VectorStep) (any, error) {
	text, isText := step.GetArgument(0).(string)

	switch {
	case isText && step.Call == "throw":
		return nil, newSampleError(o.t, text, "")
	case isText && step.Call == "newObject":
		return &fixtures.ObjectFixture{Value: text}, nil
	case isText && step.Call == "object":
		if o.objects[text] == nil {
			o.objects[text] = &fixtures.ObjectFixture{Value: text}
		}

		return o.objects[text], nil
	default:
		return nil, exception.NewVectorDefectError("The test maps no call `" + step.Call + "`")
	}
}

func (o *scriptedObject) project(step data.VectorStep, result any) (any, error) {
	if step.Call == "rejected" {
		text, _ := step.GetArgument(0).(string)

		return nil, newSampleError(o.t, text, "")
	}

	if object, isObject := result.(*fixtures.ObjectFixture); isObject {
		return object.Value, nil
	}

	return result, nil
}
