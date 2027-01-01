/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package data holds the data of a vector file.
package data

type Comparison string

const (
	// ComparisonExact compares the whole result.
	ComparisonExact Comparison = "exact"

	// ComparisonSubset compares only the keys that the expected result holds.
	ComparisonSubset Comparison = "subset"
)

type VectorCase struct {
	ID        string
	Component string
	Input     any

	// Expect applies only where Throws is nil and Fails is false.
	Expect any

	// Throws is nil where the case names no error.
	Throws *string

	// Message is nil where the case names no message of the error.
	Message *string

	Fails    bool
	Compare  Comparison
	Declared bool
}
