/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package exception holds every error that Forseti returns.
package exception

type ForsetiRuntimeError struct {
	message string
}

// Error returns the message.
func (e *ForsetiRuntimeError) Error() string {
	return e.message
}

// IsForsetiThrowable marks the error as one that Forseti returned.
func (e *ForsetiRuntimeError) IsForsetiThrowable() bool {
	return true
}

type ForsetiInvalidArgumentError struct {
	message string
}

// Error returns the message.
func (e *ForsetiInvalidArgumentError) Error() string {
	return e.message
}

// IsForsetiThrowable marks the error as one that Forseti returned.
func (e *ForsetiInvalidArgumentError) IsForsetiThrowable() bool {
	return true
}
