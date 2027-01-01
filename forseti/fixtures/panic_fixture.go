/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package fixtures

// NewPanicFixture returns a function that panics in a fixtures package.
func NewPanicFixture() func() {
	return func() {
		panic("the fixture failed")
	}
}
