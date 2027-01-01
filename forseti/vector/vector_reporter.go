/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package vector

import (
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/outcome/data"
)

type VectorReporter struct {
	loader *VectorLoader
	runner *VectorRunner
}

// NewVectorReporter creates a reporter that reads the cases with the loader, and
// checks them with the runner.
func NewVectorReporter(loader *VectorLoader, runner *VectorRunner) *VectorReporter {
	return &VectorReporter{loader: loader, runner: runner}
}

// GetRunner returns the runner that checks the cases.
func (r *VectorReporter) GetRunner() *VectorRunner {
	return r.runner
}

// RunVectors runs each case of an operation as a subtest with the id of the case.
// The subtests run one after the other.
func (r *VectorReporter) RunVectors(t *testing.T, operation string, consumer VectorConsumer) {
	t.Helper()

	cases, err := r.loader.GetCases(operation, t.TempDir())
	AssertOutcome(t, getOutcome(data.Outcome{Status: data.OutcomeStatusPass}, err))

	for _, vectorCase := range cases {
		t.Run(vectorCase.ID, func(t *testing.T) {
			AssertOutcome(t, r.runner.Check(vectorCase, consumer))
		})
	}
}

// AssertOutcome reports an outcome to a test. A gap and a skip mark the test as
// skipped, and a failure and a defect fail it. Each of them ends the test.
func AssertOutcome(tb testing.TB, outcome data.Outcome) {
	tb.Helper()

	switch outcome.Status {
	case data.OutcomeStatusPass:
	case data.OutcomeStatusGap, data.OutcomeStatusSkip:
		tb.Skip(outcome.Message)
	case data.OutcomeStatusFailure, data.OutcomeStatusDefect:
		fallthrough
	default:
		tb.Fatal(outcome.Message)
	}
}
