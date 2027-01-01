/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package source is the small source tree that the tests of the runner use as
// the code under test.
package source

// SampleParentErrorFixture is the part that the two sample errors share.
type SampleParentErrorFixture struct { //nolint:errname // The name of a fixture ends in Fixture.
	Message string
	Cause   error
}

// Error returns the message.
func (e *SampleParentErrorFixture) Error() string {
	return e.Message
}

// Unwrap returns the cause.
func (e *SampleParentErrorFixture) Unwrap() error {
	return e.Cause
}

// SampleFirstErrorFixture is an error that the sample component declares.
type SampleFirstErrorFixture struct { //nolint:errname // The name of a fixture ends in Fixture.
	SampleParentErrorFixture
}

// SampleSecondErrorFixture is another error that the sample component declares.
type SampleSecondErrorFixture struct { //nolint:errname // The name of a fixture ends in Fixture.
	SampleParentErrorFixture
}

// SampleNilErrorFixture is an error whose method panics.
type SampleNilErrorFixture struct { //nolint:errname // The name of a fixture ends in Fixture.
	Cause error
}

// Error returns the message of a cause that is nil.
func (e SampleNilErrorFixture) Error() string {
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

// PanicNilFixture raises an error that holds a nil pointer.
func PanicNilFixture() {
	var err *SampleFirstErrorFixture

	panic(err)
}
