/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package fixtures

// NamedTextFixture is a string with a type of its own.
type NamedTextFixture string

// ObjectFixture is a value that is no neutral data.
type ObjectFixture struct {
	Value int
}
