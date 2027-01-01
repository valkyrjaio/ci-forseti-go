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

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures/source"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/throwable/exception"
)

type valueError struct{}

func (valueError) Error() string {
	return "a value"
}

type failure struct{}

func (failure) Error() string {
	return "a failure"
}

func TestTheNamesOfAnError(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		err    error
		name   string
		shared string
	}{
		"a pointer":                     {exception.NewVectorDefectError("a"), "VectorDefectError", "VectorDefectException"},
		"a value":                       {valueError{}, "valueError", "valueException"},
		"an error of the source tree":   {&source.SampleFirstError{}, "SampleFirstError", "SampleFirstException"},
		"a name with no suffix":         {failure{}, "failure", "failure"},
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
