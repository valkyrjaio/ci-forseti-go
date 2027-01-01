/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package support_test

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
)

func TestReadJSONMapKeepsEachNumberAsWritten(t *testing.T) {
	t.Parallel()

	path := fixtures.WriteFileFixture(t, t.TempDir(), "a.json", ` {"whole": 9007199254740993, "decimal": 1.0} `)

	actual, err := support.ReadJSONMap(path)
	if err != nil {
		t.Fatal(err)
	}

	expected := map[string]any{"whole": json.Number("9007199254740993"), "decimal": json.Number("1.0")}
	if !reflect.DeepEqual(expected, actual) {
		t.Errorf("expected %v, and got %v", expected, actual)
	}
}

func TestReadJSONMapReportsAFileThatHoldsNoMap(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		``:                  "EOF",
		`{"a": `:            "unexpected EOF",
		`[]`:                "it holds no map",
		`"text"`:            "it holds no map",
		`{} {}`:             "it holds more than one value",
		"{\"a\": \"\xff\"}": "it is not valid UTF-8",
		`{} text`:           "it holds more than one value",
	}

	for contents, reason := range tests {
		t.Run(contents, func(t *testing.T) {
			t.Parallel()

			path := fixtures.WriteFileFixture(t, t.TempDir(), "a.json", contents)

			_, err := support.ReadJSONMap(path)

			fixtures.AssertErrorFixture(t, err, "Cannot read `"+path+"`: "+reason)
		})
	}
}

func TestReadJSONMapReportsAMissingFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "absent.json")

	_, err := support.ReadJSONMap(path)

	fixtures.AssertErrorFixture(t, err, "Cannot read `"+path+"`: no such file or directory")
}
