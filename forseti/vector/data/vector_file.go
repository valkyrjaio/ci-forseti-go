/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package data

type VectorFile struct {
	// Adapter is nil where the file names none.
	Adapter *string

	Cases []VectorCase
}
