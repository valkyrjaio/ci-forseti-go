/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package vector_test

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/checkout"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/manifest"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector/data"
)

const (
	sendFile      = "component/mail/vectors/send.json"
	sendOperation = "mail.send"
	noComponents  = `"components": []`
)

func TestLoadCasesVectors(t *testing.T) {
	t.Parallel()

	fixtures.RunHarnessVectors(t, "load-cases", func(t *testing.T, harnessCase fixtures.HarnessVectorFixture) {
		t.Helper()

		checkoutName, _ := harnessCase.Input["checkout"].(string)
		manifestName, _ := harnessCase.Input["manifest"].(string)
		operation, _ := harnessCase.Input["operation"].(string)
		path := fixtures.GetHarnessPath(t, filepath.Join("checkouts", checkoutName))
		loader := vector.NewVectorLoader(
			checkout.NewCheckout(path, nil),
			manifest.NewManifest(fixtures.GetHarnessPath(t, filepath.Join("manifests", manifestName+".json"))),
		)

		cases, err := loader.GetCases(operation, t.TempDir())
		if err != nil {
			fixtures.AssertHarnessDefect(t, harnessCase, err)

			return
		}

		if harnessCase.Expect["status"] != "pass" {
			t.Fatalf("expected the status %v, and the cases loaded", harnessCase.Expect["status"])
		}

		expected, _ := harnessCase.Expect["cases"].([]any)
		if len(cases) != len(expected) {
			t.Fatalf("expected %d cases, and got %d", len(expected), len(cases))
		}

		copies := map[string]bool{}

		for index, vectorCase := range cases {
			expectedCase, _ := expected[index].(map[string]any)
			fixturesPath := filepath.Join(path, "component", vectorCase.Component, "fixtures")
			expectedCase["input"] = replaceCopies(t, expectedCase["input"], vectorCase.Input, fixturesPath, copies)

			if actual := projectCase(vectorCase); !reflect.DeepEqual(expectedCase, actual) {
				t.Errorf("expected %v, and got %v", expectedCase, actual)
			}
		}
	})
}

// replaceCopies replaces each `copyOf` of an expected input with the path of the
// copy, after a check of the copy.
func replaceCopies(t *testing.T, expected any, actual any, directory string, copies map[string]bool) any {
	t.Helper()

	switch typed := expected.(type) {
	case map[string]any:
		if source, isCopy := typed["copyOf"].(string); isCopy {
			assertCopy(t, filepath.Join(directory, source), actual, copies)

			return actual
		}

		actualMap, _ := actual.(map[string]any)

		for key, value := range typed {
			typed[key] = replaceCopies(t, value, actualMap[key], directory, copies)
		}
	case []any:
		actualList, _ := actual.([]any)
		if len(actualList) != len(typed) {
			t.Fatalf("expected %v, and got %v", typed, actual)
		}

		for index, value := range typed {
			typed[index] = replaceCopies(t, value, actualList[index], directory, copies)
		}
	}

	return expected
}

// assertCopy checks that a path names a copy of a source that no other reference
// has.
func assertCopy(t *testing.T, source string, actual any, copies map[string]bool) {
	t.Helper()

	path, _ := actual.(string)

	expectedContents, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}

	actualContents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if string(expectedContents) != string(actualContents) {
		t.Errorf("expected %s to hold the content of %s", path, source)
	}

	if path == source || filepath.Base(path) != filepath.Base(source) || copies[path] {
		t.Errorf("expected a copy of %s of its own, and got %s", source, path)
	}

	copies[path] = true
}

// projectCase writes a case in the shape of the harness vectors.
func projectCase(vectorCase data.VectorCase) map[string]any {
	projected := map[string]any{
		"id":        vectorCase.ID,
		"component": vectorCase.Component,
		"input":     vectorCase.Input,
		"compare":   string(vectorCase.Compare),
		"declared":  vectorCase.Declared,
	}

	if vectorCase.Message != nil {
		projected["message"] = *vectorCase.Message
	}

	switch {
	case vectorCase.Fails:
		projected["fails"] = true
	case vectorCase.Throws != nil:
		projected["throws"] = *vectorCase.Throws
	default:
		projected["expect"] = vectorCase.Expect
	}

	return projected
}

// newLoader creates a loader for a checkout with one vector file and a manifest.
func newLoader(t *testing.T, file string, declared string) *vector.VectorLoader {
	t.Helper()

	directory := t.TempDir()
	fixtures.WriteFileFixture(t, directory, sendFile, file)
	fixtures.WriteFileFixture(t, directory, "component/mail/fixtures/letter.txt", "Hello")

	path := fixtures.WriteFileFixture(
		t,
		directory,
		"parity.json",
		`{"vectors": "0123456789abcdef0123456789abcdef01234567", `+declared+`}`,
	)

	return vector.NewVectorLoader(checkout.NewCheckout(directory, nil), manifest.NewManifest(path))
}

func TestACaseIsDeclaredOnlyWhenItsOwnComponentIs(t *testing.T) {
	t.Parallel()

	loader := newLoader(
		t,
		`{"operation": "mail.send", "adapter": "smtp", "cases": [{"id": "a", "expect": 1}]}`,
		`"components": ["view"], "adapters": {"mail": ["smtp"]}`,
	)

	cases, err := loader.GetCases(sendOperation, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	if cases[0].Declared {
		t.Error("expected the case not to be declared")
	}
}

func TestGetCasesReportsTheFirstDefectInOrder(t *testing.T) {
	t.Parallel()

	const withReference = `{"operation": "mail.send", "adapter": "smtp", "cases": [{"id": "a", "input": {"fixture": "absent"}, "expect": 1}]}`

	tests := map[string]struct {
		file      string
		declared  string
		operation string
		expected  string
	}{
		"the manifest before the operation": {
			`{}`, `"components": null`, "mail.absent", "parity.json is not valid: `components` must be a list of names",
		},
		"the adapter before the fixtures": {
			withReference,
			`"components": ["mail"], "adapters": {"view": ["smtp"]}`,
			sendOperation,
			"The operation `mail.send` needs the adapter `smtp`, and parity.json does not declare it for `mail`",
		},
		"a directory in place of the file": {
			`{}`, noComponents, "", "No vectors exist for the operation ``",
		},
		"a reference that is no text": {
			`{"operation": "mail.send", "cases": [{"id": "a", "input": [{"fixture": ["é/a.json"]}], "expect": 1}]}`,
			noComponents,
			sendOperation,
			"The fixture `[\"é/a.json\"]` of the component `mail` is not a file",
		},
		"the first reference of a map in order": {
			`{"operation": "mail.send", "cases": [{"id": "a", "input": {"b": {"fixture": "b"}, "a": {"fixture": "a"}}, "expect": 1}]}`,
			noComponents,
			sendOperation,
			"The fixture `a` of the component `mail` does not exist",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := newLoader(t, test.file, test.declared).GetCases(test.operation, t.TempDir())

			fixtures.AssertErrorFixture(t, err, test.expected)
		})
	}
}

func TestGetFixtureGivesTheSource(t *testing.T) {
	t.Parallel()

	path := fixtures.GetHarnessPath(t, "checkouts/valid")
	loader := vector.NewVectorLoader(checkout.NewCheckout(path, nil), manifest.NewManifest(""))

	for _, fixture := range []string{"letters", "letters/greeting.json"} {
		actual, err := loader.GetFixture("sample", fixture)
		if err != nil {
			t.Fatal(err)
		}

		if expected := filepath.Join(path, "component/sample/fixtures", fixture); actual != expected {
			t.Errorf("expected %s, and got %s", expected, actual)
		}
	}

	_, err := loader.GetFixture("sample", "absent")

	fixtures.AssertErrorFixture(t, err, "The fixture `absent` of the component `sample` does not exist")
}

func TestOperationsAreInOrderWithoutTheirExtension(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()

	// `all-by.json` comes before `all.json`, and `all` comes before `all-by`.
	for _, name := range []string{"all", "all-by"} {
		fixtures.WriteFileFixture(
			t,
			directory,
			"component/mail/vectors/"+name+".json",
			`{"operation": "mail.`+name+`", "cases": [{"id": "a", "expect": 1}]}`,
		)
	}

	fixtures.WriteFileFixture(t, directory, "component/mail/vectors/README.md", "")

	path := fixtures.GetHarnessPath(t, "manifests/declared.json")
	loader := vector.NewVectorLoader(checkout.NewCheckout(directory, nil), manifest.NewManifest(path))

	actual, err := loader.GetOperations("mail")
	if err != nil {
		t.Fatal(err)
	}

	if expected := []string{"mail.all", "mail.all-by"}; !slices.Equal(expected, actual) {
		t.Errorf("expected %q, and got %q", expected, actual)
	}
}

func TestAnAdapterOfAComponentWithNoVectorsIsUnknown(t *testing.T) {
	t.Parallel()

	loader := newLoader(t, `{}`, `"components": [], "adapters": {"view": ["b", "a"], "absent": ["c"]}`)

	actual, err := loader.GetUnknownAdapters()
	if err != nil {
		t.Fatal(err)
	}

	if expected := []string{"absent.c", "view.a", "view.b"}; !slices.Equal(expected, actual) {
		t.Errorf("expected %q, and got %q", expected, actual)
	}
}

func TestTheFirstBrokenVectorFileIsTheDefectOnEachRun(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()
	first := fixtures.WriteFileFixture(t, directory, "component/a/vectors/a.json", "[]")
	fixtures.WriteFileFixture(t, directory, "component/b/vectors/b.json", "[]")

	path := fixtures.WriteFileFixture(
		t,
		directory,
		"parity.json",
		`{"vectors": "0123456789abcdef0123456789abcdef01234567", "components": [], "adapters": {"a": [], "b": []}}`,
	)
	loader := vector.NewVectorLoader(checkout.NewCheckout(directory, nil), manifest.NewManifest(path))

	// The order of a Go map changes from run to run, so one run proves nothing.
	for range 20 {
		_, err := loader.GetUnknownAdapters()

		fixtures.AssertErrorFixture(t, err, "Cannot read `"+first+"`: it holds no map")
	}
}

func TestGetOperationsReportsABrokenManifest(t *testing.T) {
	t.Parallel()

	path := fixtures.GetHarnessPath(t, "checkouts/valid")
	loader := vector.NewVectorLoader(checkout.NewCheckout(path, nil), manifest.NewManifest("/absent.json"))

	_, err := loader.GetOperations("sample")

	fixtures.AssertErrorFixture(t, err, "Cannot read `/absent.json`: no such file or directory")
}

func TestAnOperationIsConsumedOnlyWhenItsAdapterIsDeclared(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()

	for name, adapter := range map[string]string{"list": "", "send": `"adapter": "smtp", `, "sign": `"adapter": "s3", `} {
		fixtures.WriteFileFixture(
			t,
			directory,
			"component/mail/vectors/"+name+".json",
			`{"operation": "mail.`+name+`", `+adapter+`"cases": [{"id": "a", "expect": 1}]}`,
		)
	}

	path := fixtures.WriteFileFixture(
		t,
		directory,
		"parity.json",
		`{"vectors": "0123456789abcdef0123456789abcdef01234567", "components": [], "adapters": {"mail": ["smtp", "ftp"]}}`,
	)
	loader := vector.NewVectorLoader(checkout.NewCheckout(directory, nil), manifest.NewManifest(path))

	operations, err := loader.GetOperations("mail")
	if err != nil {
		t.Fatal(err)
	}

	if expected := []string{"mail.list", "mail.send"}; !slices.Equal(expected, operations) {
		t.Errorf("expected %q, and got %q", expected, operations)
	}

	unknown, err := loader.GetUnknownAdapters()
	if err != nil {
		t.Fatal(err)
	}

	if expected := []string{"mail.ftp"}; !slices.Equal(expected, unknown) {
		t.Errorf("expected %q, and got %q", expected, unknown)
	}
}
