/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package data

type VectorStep struct {
	Call string
	Args []any

	// On is the name of the object that the step runs on. It is empty only for a
	// nested step that names none.
	On string

	// Catches makes the result of the step the name of the error.
	Catches bool
}

// GetArgument returns an argument, and nil where the step has none at the index.
func (s VectorStep) GetArgument(index int) any {
	if index >= len(s.Args) {
		return nil
	}

	return s.Args[index]
}
