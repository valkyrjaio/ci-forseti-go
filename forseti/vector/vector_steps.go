/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package vector

import (
	"reflect"
	"strconv"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/throwable/exception"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector/data"
)

const (
	// parentObject is the object of a step that names none.
	parentObject = "parent"

	// sameCall is the call that compares the results of two earlier steps.
	sameCall = "same"
)

// stepKeys holds the keys that a step can have.
var stepKeys = []string{"call", "args", "on", "catches"}

type VectorStepCall func(step data.VectorStep) (any, error)

type VectorStepProjection func(step data.VectorStep, result any) (any, error)

// RunSteps runs the `steps` of an input in order, and returns the result of each
// one. The call runs one step, and returns its raw result. The projection turns a
// raw result into neutral data, and nil stands for none.
func (r *VectorRunner) RunSteps(steps any, call VectorStepCall, project VectorStepProjection) ([]any, error) {
	list, err := getSteps(steps, parentObject)
	if err != nil {
		return nil, err
	}

	raw := make([]any, 0, len(list))
	results := make([]any, 0, len(list))

	for index, step := range list {
		value, err := runStep(step, raw, call)
		result := value

		if err == nil && hasProjection(step, project) {
			result, err = project(step, value)
		}

		if err != nil {
			if !step.Catches || isFinal(err) {
				return nil, r.getStepError(index, list, err)
			}

			value, result = nil, r.getOutermostName(err)
		}

		raw = append(raw, value)
		results = append(results, result)
	}

	return results, nil
}

// RunNestedSteps runs the steps that a call receives, such as the steps of a
// factory. A step that names no object has an empty On.
func (r *VectorRunner) RunNestedSteps(steps any, call VectorStepCall) error {
	list, err := getSteps(steps, "")
	if err != nil {
		return err
	}

	raw := make([]any, 0, len(list))

	for _, step := range list {
		value, err := runStep(step, raw, call)
		if err != nil && (!step.Catches || isFinal(err)) {
			return err
		}

		raw = append(raw, value)
	}

	return nil
}

// getStepError returns the error that leaves the steps. Only an error of the last
// step can satisfy a case.
func (r *VectorRunner) getStepError(index int, steps []data.VectorStep, err error) error {
	if index == len(steps)-1 || isFinal(err) {
		return err
	}

	return exception.NewVectorFailureError(
		"Step " + strconv.Itoa(index) + " `" + steps[index].Call + "` threw before the last step: " + r.describe(err),
	)
}

// isFinal reports whether an error is no result of the operation.
func isFinal(err error) bool {
	_, isFinal := getFinalOutcome(err)

	return isFinal
}

func hasProjection(step data.VectorStep, project VectorStepProjection) bool {
	return project != nil && !step.Catches && step.Call != sameCall
}

// runStep runs one step, and returns its raw result. A step that catches an error
// has none.
func runStep(step data.VectorStep, raw []any, call VectorStepCall) (any, error) {
	var (
		value any
		err   error
	)

	if step.Call == sameCall {
		value, err = isSameResult(step, raw)
	} else {
		value, err = call(step)
	}

	if err != nil || step.Catches {
		return nil, err
	}

	return value, nil
}

// isSameResult reports whether two earlier steps gave one object.
func isSameResult(step data.VectorStep, raw []any) (bool, error) {
	first, err := getEarlierResult(step.GetArgument(0), raw)
	if err != nil {
		return false, err
	}

	second, err := getEarlierResult(step.GetArgument(1), raw)
	if err != nil {
		return false, err
	}

	return isSameObject(first, second)
}

// getEarlierResult returns the raw result of the step that an argument names.
func getEarlierResult(argument any, raw []any) (any, error) {
	index, err := ReadInteger(argument)
	if err != nil {
		return nil, err
	}

	if index < 0 || index >= len(raw) {
		return nil, exception.NewVectorDefectError(
			"The step `same` names the step " + strconv.Itoa(index) + ", which did not run yet",
		)
	}

	return raw[index], nil
}

// isSameObject reports whether two values are one object. Go cannot compare every
// value, and a comparison of such a value panics.
func isSameObject(first any, second any) (bool, error) {
	firstValue, secondValue := reflect.ValueOf(first), reflect.ValueOf(second)

	switch {
	case reflect.TypeOf(first) != reflect.TypeOf(second):
		return false, nil
	case first == nil:
		return true, nil
	case firstValue.Kind() == reflect.Map:
		return firstValue.Pointer() == secondValue.Pointer(), nil
	case firstValue.Kind() == reflect.Slice:
		return firstValue.Pointer() == secondValue.Pointer() && firstValue.Len() == secondValue.Len(), nil
	case firstValue.Comparable() && secondValue.Comparable():
		return first == second, nil
	default:
		return false, exception.NewVectorDefectError(
			"The step `same` cannot compare two values of the type `" + firstValue.Type().String() + "`",
		)
	}
}

// getSteps returns the steps of an input. A step that names no object gets the
// given one.
func getSteps(value any, object string) ([]data.VectorStep, error) {
	list, err := ReadList(value)
	if err != nil {
		return nil, err
	}

	steps := make([]data.VectorStep, 0, len(list))

	for index, item := range list {
		step, err := getStep(index, item, object)
		if err != nil {
			return nil, err
		}

		steps = append(steps, step)
	}

	return steps, nil
}

func getStep(index int, value any, object string) (data.VectorStep, error) {
	step := data.VectorStep{Args: []any{}, On: object}

	values, err := ReadMap(value)
	if err != nil {
		return step, err
	}

	key, isUnknown := support.GetUnknownKey(values, stepKeys)
	if isUnknown {
		return step, newStepError(index, "holds the unknown key `"+key+"`")
	}

	if values["call"] == nil {
		return step, newStepError(index, "has no `call`")
	}

	step.Call, err = ReadString(values["call"])
	if err != nil {
		return step, err
	}

	err = readKey(values["args"], ReadList, &step.Args)
	if err != nil {
		return step, err
	}

	err = readKey(values["on"], ReadString, &step.On)
	if err != nil {
		return step, err
	}

	return step, readKey(values["catches"], ReadBoolean, &step.Catches)
}

// readKey reads the value of a key into a target, which keeps its value where the
// key is missing.
func readKey[T any](value any, read func(value any) (T, error), target *T) error {
	result, err := ReadOptional(value, read)
	if err != nil {
		return err
	}

	if result != nil {
		*target = *result
	}

	return nil
}

func newStepError(index int, reason string) error {
	return exception.NewVectorDefectError("Step " + strconv.Itoa(index) + " " + reason)
}
