/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package data_test

import (
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector/data"
)

func TestGetArgumentGivesNilForAMissingOne(t *testing.T) {
	t.Parallel()

	step := data.VectorStep{Call: "add", Args: []any{"a"}}

	if first, second := step.GetArgument(0), step.GetArgument(1); first != "a" || second != nil {
		t.Errorf("expected a and nil, and got %v and %v", first, second)
	}
}
