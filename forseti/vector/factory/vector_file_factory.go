/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package factory creates the data of a vector file.
package factory

import (
	"fmt"
	"strings"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/throwable/exception"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector/data"
)

const (
	operationKey = "operation"
	returnsKey   = "returns"
	compareKey   = "compare"
	adapterKey   = "adapter"
	casesKey     = "cases"
	idKey        = "id"
	inputKey     = "input"
	expectKey    = "expect"
	throwsKey    = "throws"
	messageKey   = "message"
	failsKey     = "fails"
)

var (
	fileKeys    = []string{operationKey, returnsKey, compareKey, adapterKey, casesKey}
	caseKeys    = []string{idKey, inputKey, expectKey, throwsKey, messageKey, failsKey}
	outcomeKeys = []string{expectKey, throwsKey, failsKey}
)

// NewVectorFileFromMap creates a vector file from its decoded map. Declared says
// whether the manifest declares the component of the operation.
func NewVectorFileFromMap(operation string, values map[string]any, declared bool) (*data.VectorFile, error) {
	if unknown, found := support.GetUnknownKey(values, fileKeys); found {
		return nil, newInvalidError(operation, "it holds the unknown key `"+unknown+"`")
	}

	if named, isString := values[operationKey].(string); !isString || named != operation {
		return nil, newInvalidError(operation, "it names the operation `"+named+"`")
	}

	compare, err := getCompare(operation, values)
	if err != nil {
		return nil, err
	}

	adapter, isString := getOptionalString(values, adapterKey)
	if !isString {
		return nil, newInvalidError(operation, "`adapter` must be a string")
	}

	cases, err := getCases(operation, values[casesKey], compare, declared)
	if err != nil {
		return nil, err
	}

	return &data.VectorFile{Adapter: adapter, Cases: cases}, nil
}

// getCompare returns the comparison of the file, which is exact where the file
// names none.
func getCompare(operation string, values map[string]any) (data.Comparison, error) {
	value, found := values[compareKey]
	if !found {
		return data.ComparisonExact, nil
	}

	if value != string(data.ComparisonSubset) {
		return "", newInvalidError(operation, "`compare` must be `subset`")
	}

	return data.ComparisonSubset, nil
}

// getCases returns each case of the file, in order.
func getCases(operation string, value any, compare data.Comparison, declared bool) ([]data.VectorCase, error) {
	list, isList := value.([]any)
	if !isList || len(list) == 0 {
		return nil, newInvalidError(operation, "it holds no cases")
	}

	component, _, _ := strings.Cut(operation, ".")
	cases := make([]data.VectorCase, 0, len(list))
	ids := make(map[string]bool, len(list))

	for index, item := range list {
		// A value that is not a map gives an empty map, which has no id.
		values, _ := item.(map[string]any)

		id, isString := values[idKey].(string)
		if !isString || id == "" {
			return nil, newInvalidError(operation, fmt.Sprintf("case %d has no id", index))
		}

		if ids[id] {
			return nil, newInvalidError(operation, "the id `"+id+"` appears twice")
		}

		ids[id] = true

		reason := getInvalidReason(id, values)
		if reason != "" {
			return nil, newInvalidError(operation, reason)
		}

		// The check above leaves each of these a string or nil.
		throws, _ := getOptionalString(values, throwsKey)
		message, _ := getOptionalString(values, messageKey)
		_, fails := values[failsKey]

		cases = append(cases, data.VectorCase{
			ID:        id,
			Component: component,
			Input:     values[inputKey],
			Expect:    values[expectKey],
			Throws:    throws,
			Message:   message,
			Fails:     fails,
			Compare:   compare,
			Declared:  declared,
		})
	}

	return cases, nil
}

// getInvalidReason returns why a case with an id is not valid, and an empty text
// for a valid case.
func getInvalidReason(id string, values map[string]any) string {
	if unknown, found := support.GetUnknownKey(values, caseKeys); found {
		return "the case `" + id + "` holds the unknown key `" + unknown + "`"
	}

	if countKeys(values, outcomeKeys) != 1 {
		return "the case `" + id + "` must hold one of `expect`, `throws` and `fails`"
	}

	throws, isString := getOptionalString(values, throwsKey)
	if !isString {
		return "`throws` of the case `" + id + "` must be a string"
	}

	message, isString := getOptionalString(values, messageKey)
	if !isString || (message != nil && throws == nil) {
		return "`message` of the case `" + id + "` must be a string beside `throws`"
	}

	if fails, found := values[failsKey]; found && fails != true {
		return "`fails` of the case `" + id + "` must be `true`"
	}

	return ""
}

// countKeys returns how many of the keys a map holds.
func countKeys(values map[string]any, keys []string) int {
	count := 0

	for _, key := range keys {
		if _, found := values[key]; found {
			count++
		}
	}

	return count
}

// getOptionalString returns the string of a key, and nil where the map does not
// hold the key. It reports false for a value that is not a string.
func getOptionalString(values map[string]any, key string) (*string, bool) {
	value, found := values[key]
	if !found {
		return nil, true
	}

	text, isString := value.(string)
	if !isString {
		return nil, false
	}

	return &text, true
}

// newInvalidError builds the error for a vector file that is not valid.
func newInvalidError(operation string, reason string) error {
	return exception.NewVectorDefectError("The vector file of the operation `" + operation + "` is not valid: " + reason)
}
