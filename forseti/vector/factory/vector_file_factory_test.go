/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package factory_test

import (
	"encoding/json"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector/data"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector/factory"
)

const operation = "mail.send"

// createFile creates the vector file of the operation from its JSON.
func createFile(t *testing.T, contents string, declared bool) (*data.VectorFile, error) {
	t.Helper()

	var values map[string]any

	err := json.Unmarshal([]byte(contents), &values)
	if err != nil {
		t.Fatal(err)
	}

	return factory.NewVectorFileFromMap(operation, values, declared)
}

func TestAFileWithNoOptionalKey(t *testing.T) {
	t.Parallel()

	file, err := createFile(t, `{"operation": "mail.send", "cases": [{"id": "a", "expect": null}]}`, true)
	if err != nil {
		t.Fatal(err)
	}

	if file.Adapter != nil {
		t.Errorf("expected no adapter, and got %q", *file.Adapter)
	}

	expected := data.VectorCase{
		ID:        "a",
		Component: "mail",
		Input:     nil,
		Expect:    nil,
		Throws:    nil,
		Message:   nil,
		Fails:     false,
		Compare:   data.ComparisonExact,
		Declared:  true,
	}
	if len(file.Cases) != 1 || file.Cases[0] != expected {
		t.Errorf("expected only %#v, and got %#v", expected, file.Cases)
	}
}

func TestEveryCaseTakesTheComparisonOfItsFile(t *testing.T) {
	t.Parallel()

	file, err := createFile(
		t,
		`{"operation": "mail.send", "compare": "subset", "cases": [{"id": "a", "expect": 1}, {"id": "b", "fails": true}]}`,
		false,
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, vectorCase := range file.Cases {
		if vectorCase.Compare != data.ComparisonSubset || vectorCase.Declared {
			t.Errorf("expected an undeclared subset, and got %#v", vectorCase)
		}
	}

	if file.Cases[0].Fails || !file.Cases[1].Fails {
		t.Errorf("expected only the second case to fail, and got %#v", file.Cases)
	}
}

func TestAnEmptyTextIsAValue(t *testing.T) {
	t.Parallel()

	file, err := createFile(
		t,
		`{"operation": "mail.send", "adapter": "", "cases": [{"id": "a", "throws": "", "message": ""}]}`,
		false,
	)
	if err != nil {
		t.Fatal(err)
	}

	if file.Adapter == nil || file.Cases[0].Throws == nil || file.Cases[0].Message == nil {
		t.Errorf("expected an empty text for each key, and got %#v", file)
	}
}

func TestAFileThatIsNotValid(t *testing.T) {
	t.Parallel()

	const (
		compareReason = "`compare` must be `subset`"
		casesReason   = "it holds no cases"
		idReason      = "case 0 has no id"
	)

	tests := map[string]string{
		`{"zeta": 1, "alpha": 1}`:                                                            "it holds the unknown key `alpha`",
		`{"operation": null}`:                                                                "it names the operation ``",
		`{"operation": "mail.read", "compare": 1}`:                                           "it names the operation `mail.read`",
		`{"operation": "mail.send", "compare": "exact"}`:                                     compareReason,
		`{"operation": "mail.send", "compare": null, "adapter": null}`:                       compareReason,
		`{"operation": "mail.send", "adapter": null, "cases": null}`:                         "`adapter` must be a string",
		`{"operation": "mail.send", "cases": {"a": 1}}`:                                      casesReason,
		`{"operation": "mail.send", "cases": []}`:                                            casesReason,
		`{"operation": "mail.send", "cases": ["a"]}`:                                         idReason,
		`{"operation": "mail.send", "cases": [{"id": ""}]}`:                                  idReason,
		`{"operation": "mail.send", "cases": [{"id": "a"}, {}]}`:                             "the case `a` must hold one of `expect`, `throws` and `fails`",
		`{"operation": "mail.send", "cases": [{"id": "a", "z": 1, "b": 1}]}`:                 "the case `a` holds the unknown key `b`",
		`{"operation": "mail.send", "cases": [{"id": "a", "throws": null}]}`:                 "`throws` of the case `a` must be a string",
		`{"operation": "mail.send", "cases": [{"id": "a", "fails": null}]}`:                  "`fails` of the case `a` must be `true`",
		`{"operation": "mail.send", "cases": [{"id": "a", "throws": "b", "message": null}]}`: "`message` of the case `a` must be a string beside `throws`",
		`{"operation": "mail.send", "cases": [{"id": "a", "expect": 1, "message": "b"}]}`:    "`message` of the case `a` must be a string beside `throws`",
		`{"operation": "mail.send", "cases": [{"id": "a", "expect": 1}, {"id": "a"}]}`:       "the id `a` appears twice",
	}

	for contents, reason := range tests {
		t.Run(contents, func(t *testing.T) {
			t.Parallel()

			_, err := createFile(t, contents, false)

			fixtures.AssertErrorFixture(
				t,
				err,
				"The vector file of the operation `mail.send` is not valid: "+reason,
			)
		})
	}
}
