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
	"reflect"
	"strconv"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector/data"
)

// newStep creates the map of one step.
func newStep(call string, args ...any) map[string]any {
	return map[string]any{"call": call, "args": args}
}

// newStepWith creates the map of one step, with another value for one key.
func newStepWith(key string, value any) map[string]any {
	step := newStep("a")
	step[key] = value

	return step
}

// newNumber creates a number as a vector holds it.
func newNumber(value int) json.Number {
	return json.Number(strconv.Itoa(value))
}

// returnNothing is a call that does nothing.
func returnNothing(data.VectorStep) (any, error) {
	return nil, nil //nolint:nilnil // The call returns nothing.
}

func TestAStepHoldsEachKey(t *testing.T) {
	t.Parallel()

	eachKey := newStep("a", "b", nil)
	eachKey["on"] = "child"
	eachKey["catches"] = true

	tests := map[string]struct {
		step     map[string]any
		expected data.VectorStep
	}{
		"each key": {
			eachKey,
			data.VectorStep{Call: "a", Args: []any{"b", nil}, On: "child", Catches: true},
		},
		"the default of each key": {
			map[string]any{"call": "a"},
			data.VectorStep{Call: "a", Args: []any{}, On: "parent", Catches: false},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var actual data.VectorStep

			_, err := newSampleRunner(t, nil).RunSteps([]any{test.step}, func(step data.VectorStep) (any, error) {
				actual = step

				return returnNothing(step)
			}, nil)
			if err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(test.expected, actual) {
				t.Errorf("expected %#v, and got %#v", test.expected, actual)
			}
		})
	}
}

func TestStepsThatAreNotValidAreADefect(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		steps   any
		message string
	}{
		"no list":               {nil, "The test reads a list, and the vector holds null"},
		"a step that is no map": {[]any{"a"}, `The test reads a map, and the vector holds "a"`},
		"a step with no call":   {[]any{newStep("a"), newStepWith("call", nil)}, "Step 1 has no `call`"},
		"an unknown key":        {[]any{newStepWith("argument", true)}, "Step 0 holds the unknown key `argument`"},
		"another call":          {[]any{newStepWith("call", true)}, "The test reads a string, and the vector holds true"},
		"other arguments":       {[]any{newStepWith("args", "b")}, `The test reads a list, and the vector holds "b"`},
		"another object":        {[]any{newStepWith("on", true)}, "The test reads a string, and the vector holds true"},
		"another catch":         {[]any{newStepWith("catches", "b")}, `The test reads a boolean, and the vector holds "b"`},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			runner := newSampleRunner(t, nil)

			_, err := runner.RunSteps(test.steps, returnNothing, nil)

			fixtures.AssertErrorFixture(t, err, test.message)
			fixtures.AssertErrorFixture(t, runner.RunNestedSteps(test.steps, returnNothing), test.message)
		})
	}
}

func TestSameComparesTwoObjects(t *testing.T) {
	t.Parallel()

	values := map[string]int{"a": 1}
	list := []int{1, 2}
	object := &fixtures.ObjectFixture{Value: 1}

	tests := map[string]struct {
		first    any
		second   any
		expected bool
	}{
		"one pointer":                {object, object, true},
		"two pointers":               {object, &fixtures.ObjectFixture{Value: 1}, false},
		"one map":                    {values, values, true},
		"two maps":                   {values, map[string]int{"a": 1}, false},
		"one slice":                  {list, list, true},
		"two slices":                 {list, []int{1, 2}, false},
		"two slices of one array":    {list, list[:1], false},
		"two equal values":           {"a", "a", true},
		"two types":                  {1, "a", false},
		"null and null":              {nil, nil, true},
		"null and another value":     {nil, object, false},
		"an empty slice of a list":   {list[:0], list[:0], true},
		"two nil pointers of a type": {(*struct{})(nil), (*struct{})(nil), true},
		"two nil slices":             {[]int(nil), []int(nil), true},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			results, err := runSame(t, test.first, test.second)
			if err != nil {
				t.Fatal(err)
			}

			if results[2] != test.expected {
				t.Errorf("expected %t, and got %v", test.expected, results[2])
			}
		})
	}
}

// runSame gives the results of two calls, and of a step that compares them.
func runSame(t *testing.T, first any, second any) ([]any, error) {
	t.Helper()

	steps := []any{newStep("first"), newStep("second"), newStep("same", newNumber(0), newNumber(1))}

	return newSampleRunner(t, nil).RunSteps(steps, func(step data.VectorStep) (any, error) {
		if step.Call == "first" {
			return first, nil
		}

		return second, nil
	}, nil)
}

func TestSameReportsValuesThatItCannotTellApart(t *testing.T) {
	t.Parallel()

	const (
		noIdentity = ", which has no identity. Return a pointer"
		noSize     = ", which takes no memory, so two objects can have one address. Add a field or an element"
	)

	tests := map[string]struct {
		value   any
		message string
	}{
		"a struct":                    {fixtures.ObjectFixture{Value: 1}, "`fixtures.ObjectFixture`" + noIdentity},
		"an array":                    {[1]int{1}, "`[1]int`" + noIdentity},
		"a function":                  {returnNothing, "`func(data.VectorStep) (interface {}, error)`" + noIdentity},
		"a pointer to an empty type":  {&struct{}{}, "`*struct {}`" + noSize},
		"a slice with no capacity":    {[]int{}, "`[]int`" + noSize},
		"a slice of an empty type":    {make([]struct{}, 1), "`[]struct {}`" + noSize},
		"a pointer to an empty array": {&[0]int{}, "`*[0]int`" + noSize},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := runSame(t, test.value, test.value)

			fixtures.AssertErrorFixture(t, err, "The step `same` cannot compare two values of the type "+test.message)
		})
	}
}

func TestALaterStepDoesNotChangeAnEarlierResult(t *testing.T) {
	t.Parallel()

	values := map[string]any{}

	results, err := newSampleRunner(t, nil).RunSteps([]any{newStep("a"), newStep("b")}, func(step data.VectorStep) (any, error) {
		values[step.Call] = true

		return values, nil
	}, nil)
	expected := []any{map[string]any{"a": true}, map[string]any{"a": true, "b": true}}

	if err != nil || !reflect.DeepEqual(results, expected) {
		t.Errorf("expected %v, and got %v and %v", expected, results, err)
	}
}

func TestTheProjectionDoesNotRunForSame(t *testing.T) {
	t.Parallel()

	steps := []any{newStep("a"), newStep("same", newNumber(0), newNumber(0))}

	results, err := newSampleRunner(t, nil).RunSteps(steps, returnNothing, func(step data.VectorStep, _ any) (any, error) {
		return step.Call, nil
	})
	if err != nil || !reflect.DeepEqual(results, []any{"a", true}) {
		t.Errorf("expected a and true, and got %v and %v", results, err)
	}
}

func TestSameReadsACaughtErrorAsNull(t *testing.T) {
	t.Parallel()

	steps := []any{newStepWith("catches", true), newStep("b"), newStep("same", newNumber(0), newNumber(1))}

	results, err := newSampleRunner(t, nil).RunSteps(steps, func(step data.VectorStep) (any, error) {
		if step.Catches {
			return "a", fixtures.NilPartErrorFixture{}
		}

		return returnNothing(step)
	}, nil)
	if err != nil || !reflect.DeepEqual(results, []any{"NilPartException", nil, true}) {
		t.Errorf("expected the name, null and true, and got %v and %v", results, err)
	}
}

func TestSameNamesTwoEarlierSteps(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		args    []any
		message string
	}{
		"no first step":      {nil, "The test reads an integer, and the vector holds null"},
		"no second step":     {[]any{newNumber(0)}, "The test reads an integer, and the vector holds null"},
		"a later step":       {[]any{newNumber(0), newNumber(1)}, "The step `same` names the step 1, which did not run yet"},
		"a step before zero": {[]any{newNumber(-1), newNumber(0)}, "The step `same` names the step -1, which did not run yet"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			steps := []any{newStep("a"), newStep("same", test.args...)}

			_, err := newSampleRunner(t, nil).RunSteps(steps, returnNothing, nil)

			fixtures.AssertErrorFixture(t, err, test.message)
		})
	}
}

func TestACaughtSameStepGivesNull(t *testing.T) {
	t.Parallel()

	same := newStep("same", newNumber(0), newNumber(0))
	same["catches"] = true

	results, err := newSampleRunner(t, nil).RunSteps([]any{newStep("a"), same}, returnNothing, nil)
	if err != nil || !reflect.DeepEqual(results, []any{nil, nil}) {
		t.Errorf("expected two nulls, and got %v and %v", results, err)
	}
}

func TestACaughtStepDoesNotCatchANilError(t *testing.T) {
	t.Parallel()

	var typedNil *fixtures.DoubleErrorFixture

	step := newStepWith("catches", true)
	runner := newSampleRunner(t, nil)
	call := func(step data.VectorStep) (any, error) {
		if step.Catches {
			return nil, typedNil
		}

		return returnNothing(step)
	}

	_, err := runner.RunSteps([]any{step, newStep("b")}, call, nil)
	if !isTypedNil(err) {
		t.Errorf("expected the nil error, and got %v", err)
	}

	err = runner.RunNestedSteps([]any{step, newStep("b")}, call)
	if !isTypedNil(err) {
		t.Errorf("expected the nil error, and got %v", err)
	}
}

// isTypedNil reports whether an error holds a nil pointer.
func isTypedNil(err error) bool {
	value := reflect.ValueOf(err)

	return value.Kind() == reflect.Pointer && value.IsNil()
}
