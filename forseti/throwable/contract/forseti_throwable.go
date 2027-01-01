/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type ForsetiThrowable interface {
	error

	// IsForsetiThrowable marks the error as one that Forseti returned.
	IsForsetiThrowable() bool
}
