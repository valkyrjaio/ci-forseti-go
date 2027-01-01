/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package support_test

import (
	"reflect"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
)

func TestGetMap(t *testing.T) {
	t.Parallel()

	filled := map[string]any{"a": 1}

	if actual, isMap := support.GetMap(filled); !isMap || !reflect.DeepEqual(filled, actual) {
		t.Errorf("expected %v, and got %v", filled, actual)
	}

	if actual, isMap := support.GetMap([]any{}); !isMap || len(actual) != 0 {
		t.Errorf("expected an empty list to be an empty map, and got %v", actual)
	}

	for _, value := range []any{nil, "a", []any{1}} {
		if actual, isMap := support.GetMap(value); isMap {
			t.Errorf("expected %v to be no map, and got %v", value, actual)
		}
	}
}

func TestGetList(t *testing.T) {
	t.Parallel()

	filled := []any{1, "a"}

	if actual, isList := support.GetList(filled); !isList || !reflect.DeepEqual(filled, actual) {
		t.Errorf("expected %v, and got %v", filled, actual)
	}

	if actual, isList := support.GetList(map[string]any{}); !isList || len(actual) != 0 {
		t.Errorf("expected an empty map to be an empty list, and got %v", actual)
	}

	for _, value := range []any{nil, "a", map[string]any{"a": 1}} {
		if actual, isList := support.GetList(value); isList {
			t.Errorf("expected %v to be no list, and got %v", value, actual)
		}
	}
}

func TestGetStrings(t *testing.T) {
	t.Parallel()

	expected := []string{"b", "a"}

	if actual, isList := support.GetStrings([]any{"b", "a"}); !isList || !reflect.DeepEqual(expected, actual) {
		t.Errorf("expected %v, and got %v", expected, actual)
	}

	for _, value := range []any{nil, "a", []any{"a", 1}} {
		if actual, isList := support.GetStrings(value); isList {
			t.Errorf("expected %v to be no list of strings, and got %v", value, actual)
		}
	}
}

func TestGetUnknownKey(t *testing.T) {
	t.Parallel()

	known := []string{"b"}

	if actual, found := support.GetUnknownKey(map[string]any{"d": 1, "c": 1, "b": 1}, known); !found || actual != "c" {
		t.Errorf("expected the key c, and got %q", actual)
	}

	if actual, found := support.GetUnknownKey(map[string]any{"b": 1}, known); found {
		t.Errorf("expected no unknown key, and got %q", actual)
	}
}
