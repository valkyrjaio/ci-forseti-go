/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package exception

type VectorDefectError struct {
	ForsetiRuntimeError
}

// NewVectorDefectError builds the error for a mistake in a test, a manifest, a
// checkout or a vector file.
func NewVectorDefectError(message string) *VectorDefectError {
	return &VectorDefectError{ForsetiRuntimeError: ForsetiRuntimeError{message: message}}
}
