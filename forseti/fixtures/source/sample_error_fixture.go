/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package source is the small source tree that the tests of the runner use as
// the code under test. The vectors give the names of the errors.
package source

// SampleParentError is the part that the two sample errors share.
type SampleParentError struct {
	Message string
	Cause   error
}

// Error returns the message.
func (e *SampleParentError) Error() string {
	return e.Message
}

// Unwrap returns the cause.
func (e *SampleParentError) Unwrap() error {
	return e.Cause
}

// SampleFirstError is an error that the sample component declares.
type SampleFirstError struct {
	SampleParentError
}

// SampleSecondError is another error that the sample component declares.
type SampleSecondError struct {
	SampleParentError
}

// SampleNilError is an error whose method panics.
type SampleNilError struct {
	Cause error
}

// Error returns the message of a cause that is nil.
func (e SampleNilError) Error() string {
	return e.Cause.Error()
}

// PanicFixture raises the native error of the source tree.
func PanicFixture() {
	panic("the source failed")
}

// NewPanicFixture returns a function that panics in the source tree.
func NewPanicFixture() func() {
	return func() {
		panic("the source failed")
	}
}

// RaiseAgainFixture calls a function, and raises its panic again after a cleanup.
func RaiseAgainFixture(run func()) {
	defer func() {
		panic(recover())
	}()

	run()
}

// CleanUpFixture panics, and calls a function while that panic runs.
func CleanUpFixture(cleanUp func()) {
	defer cleanUp()

	PanicFixture()
}
