/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package data holds the outcome of a check.
package data

type OutcomeStatus string

const (
	OutcomeStatusPass    OutcomeStatus = "pass"
	OutcomeStatusFailure OutcomeStatus = "failure"
	OutcomeStatusGap     OutcomeStatus = "gap"
	OutcomeStatusDefect  OutcomeStatus = "defect"
	OutcomeStatusSkip    OutcomeStatus = "skip"
)

type Outcome struct {
	Status OutcomeStatus

	// Message is the reason for any other status than a pass.
	Message string
}
