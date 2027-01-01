/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package fixtures

import (
	"fmt"
	"testing"
)

// RecordingTestFixture is a test that records how it was ended.
type RecordingTestFixture struct {
	testing.TB

	// Report is the name of the method that ended the test, and its message.
	Report string
}

// Helper does nothing.
func (f *RecordingTestFixture) Helper() {}

// Skip records the message.
func (f *RecordingTestFixture) Skip(args ...any) {
	f.Report += "skip: " + fmt.Sprint(args...)
}

// Fatal records the message.
func (f *RecordingTestFixture) Fatal(args ...any) {
	f.Report += "fatal: " + fmt.Sprint(args...)
}
