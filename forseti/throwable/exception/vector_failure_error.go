/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package exception

type VectorFailureError struct {
	ForsetiRuntimeError
}

// NewVectorFailureError builds the error for a failure that satisfies no case.
func NewVectorFailureError(message string) *VectorFailureError {
	return &VectorFailureError{ForsetiRuntimeError: ForsetiRuntimeError{message: message}}
}
