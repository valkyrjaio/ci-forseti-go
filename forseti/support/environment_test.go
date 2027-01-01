/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package support_test

import (
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
)

func TestGetVariableReadsAnEnvironment(t *testing.T) {
	t.Parallel()

	environment := []string{"NAME=first", "NAME=a=b", "NAME_OTHER=other", "EMPTY="}

	for name, expected := range map[string]string{"NAME": "a=b", "EMPTY": "", "ABSENT": ""} {
		if actual := support.GetVariable(environment, name); actual != expected {
			t.Errorf("expected %q for %s, and got %q", expected, name, actual)
		}
	}
}

func TestGetVariableReadsTheProcessOnlyForANilEnvironment(t *testing.T) {
	t.Setenv("FORSETI_VARIABLE", "process")

	if actual := support.GetVariable(nil, "FORSETI_VARIABLE"); actual != "process" {
		t.Errorf("expected the value of the process, and got %q", actual)
	}

	if actual := support.GetVariable([]string{}, "FORSETI_VARIABLE"); actual != "" {
		t.Errorf("expected no value, and got %q", actual)
	}
}
