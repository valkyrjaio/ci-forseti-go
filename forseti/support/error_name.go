/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package support

import (
	"reflect"
	"strings"
)

// GetErrorName returns the name of the type of an error, with no package and no
// pointer.
func GetErrorName(err error) string {
	return getErrorType(err).Name()
}

// GetSharedErrorName returns the name that the vectors give an error, which has
// the suffix `Exception` in place of `Error`. It returns an empty text for an
// error of the standard library, which has no shared name.
func GetSharedErrorName(err error) string {
	// The go command reserves a path with no dot in its first element for the
	// standard library.
	module, _, _ := strings.Cut(getErrorType(err).PkgPath(), "/")
	if !strings.Contains(module, ".") {
		return ""
	}

	name := GetErrorName(err)

	if base, isError := strings.CutSuffix(name, "Error"); isError {
		return base + "Exception"
	}

	return name
}

func getErrorType(err error) reflect.Type {
	errorType := reflect.TypeOf(err)
	if errorType.Kind() == reflect.Pointer {
		return errorType.Elem()
	}

	return errorType
}
