/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package fixtures

// DoubleErrorFixture is an error that a test double returns.
type DoubleErrorFixture struct { //nolint:errname // The name of a fixture ends in Fixture.
	Message string
}

// Error returns the message.
func (e *DoubleErrorFixture) Error() string {
	return e.Message
}

// NilPartErrorFixture is an error that wraps a nil error.
type NilPartErrorFixture struct{} //nolint:errname // The name of a fixture ends in Fixture.

// Error returns the message.
func (NilPartErrorFixture) Error() string {
	return "a nil part"
}

// Unwrap returns the nil error.
func (NilPartErrorFixture) Unwrap() []error {
	return []error{nil}
}
