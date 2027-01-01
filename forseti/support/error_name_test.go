/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package support_test

import (
	"errors"
	"io/fs"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures/source"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/throwable/exception"
)

func TestTheNamesOfAnError(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		err    error
		name   string
		shared string
	}{
		"a pointer":                     {exception.NewVectorDefectError("a"), "VectorDefectError", "VectorDefectException"},
		"a value":                       {source.SampleNilErrorFixture{}, "SampleNilErrorFixture", "SampleNilErrorFixture"},
		"an error of the source tree":   {&source.SampleFirstErrorFixture{}, "SampleFirstErrorFixture", "SampleFirstErrorFixture"},
		"a name with no suffix":         {&fixtures.DoubleErrorFixture{}, "DoubleErrorFixture", "DoubleErrorFixture"},
		"an error of the library":       {errors.New("a"), "errorString", ""},
		"an error of a library package": {&fs.PathError{}, "PathError", ""},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if actual := support.GetErrorName(test.err); actual != test.name {
				t.Errorf("expected the name %q, and got %q", test.name, actual)
			}

			if actual := support.GetSharedErrorName(test.err); actual != test.shared {
				t.Errorf("expected the shared name %q, and got %q", test.shared, actual)
			}
		})
	}
}
