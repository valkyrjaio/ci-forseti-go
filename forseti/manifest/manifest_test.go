/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package manifest_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/manifest"
)

const (
	revision = "0123456789abcdef0123456789abcdef01234567"
	pin      = `"vectors": "` + revision + `"`
)

// values holds what each getter of a manifest returns.
type values struct {
	revision   string
	components []string
	adapters   []string
	unbuilt    []string
}

// readValues calls each getter, and returns the error of each one.
func readValues(read *manifest.Manifest) (values, []error) {
	pinned, revisionErr := read.GetPinnedRevision()
	components, componentsErr := read.GetDeclaredComponents()
	adapters, adaptersErr := read.GetDeclaredAdapters("mail")
	unbuilt, unbuiltErr := read.GetUnbuiltProviders()

	return values{pinned, components, adapters, unbuilt},
		[]error{revisionErr, componentsErr, adaptersErr, unbuiltErr}
}

func TestEachKeyHasAGetter(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		contents string
		expected values
	}{
		"every key": {
			`{` + pin + `, "components": ["mail", "view"], "adapters": {"mail": ["smtp"]}, "unbuiltProviders": ["queue"]}`,
			values{revision, []string{"mail", "view"}, []string{"smtp"}, []string{"queue"}},
		},
		"no optional key": {
			`{` + pin + `, "components": []}`,
			values{revision, []string{}, nil, []string{}},
		},
		"an empty map for a list, and an empty list for a map": {
			`{` + pin + `, "components": {}, "adapters": [], "unbuiltProviders": {}}`,
			values{revision, []string{}, nil, []string{}},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			path := fixtures.WriteFileFixture(t, t.TempDir(), "parity.json", test.contents)

			actual, errs := readValues(manifest.NewManifest(path))
			for _, err := range errs {
				if err != nil {
					t.Fatal(err)
				}
			}

			if !reflect.DeepEqual(test.expected, actual) {
				t.Errorf("expected %#v, and got %#v", test.expected, actual)
			}
		})
	}
}

func TestEachGetterReportsAManifestThatIsNotValid(t *testing.T) {
	t.Parallel()

	const (
		revisionReason   = "`vectors` must be a full commit SHA"
		componentsReason = "`components` must be a list of names"
		adaptersReason   = "`adapters` must map each component to a list of names"
		unbuiltReason    = "`unbuiltProviders` must be a list of names"
	)

	tests := map[string]string{
		`{"zeta": 1, "alpha": 1}`:                                     "it holds the unknown key `alpha`",
		`{"vectors": "0123456789abcdef0123456789abcdef0123456"}`:      revisionReason,
		`{"vectors": 1, "components": []}`:                            revisionReason,
		`{"vectors": "0123456789abcdef0123456789abcdef01234567\n"}`:   revisionReason,
		`{` + pin + `, "components": null}`:                           componentsReason,
		`{` + pin + `, "components": ["mail", 1]}`:                    componentsReason,
		`{` + pin + `, "components": [], "adapters": null}`:           adaptersReason,
		`{` + pin + `, "components": [], "adapters": ["mail"]}`:       adaptersReason,
		`{` + pin + `, "components": [], "adapters": {"mail": "s3"}}`: adaptersReason,
		`{` + pin + `, "components": [], "unbuiltProviders": null}`:   unbuiltReason,
	}

	for contents, reason := range tests {
		t.Run(contents, func(t *testing.T) {
			t.Parallel()

			path := fixtures.WriteFileFixture(t, t.TempDir(), "parity.json", contents)

			_, errs := readValues(manifest.NewManifest(path))
			for _, err := range errs {
				fixtures.AssertErrorFixture(t, err, "parity.json is not valid: "+reason)
			}
		})
	}
}

func TestEachGetterReportsAFileThatCannotBeRead(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "absent.json")

	_, errs := readValues(manifest.NewManifest(path))
	for _, err := range errs {
		fixtures.AssertErrorFixture(t, err, "Cannot read `"+path+"`: no such file or directory")
	}
}

func TestEachGetterGivesAListOfItsOwn(t *testing.T) {
	t.Parallel()

	path := fixtures.WriteFileFixture(
		t,
		t.TempDir(),
		"parity.json",
		`{`+pin+`, "components": ["mail"], "adapters": {"mail": ["smtp"]}, "unbuiltProviders": ["queue"]}`,
	)
	read := manifest.NewManifest(path)

	// The file is read once, so the later calls need no file.
	first, _ := readValues(read)

	err := os.Remove(path)
	if err != nil {
		t.Fatal(err)
	}

	first.components[0], first.adapters[0], first.unbuilt[0] = "", "", ""

	expected := values{revision, []string{"mail"}, []string{"smtp"}, []string{"queue"}}

	if second, _ := readValues(read); !reflect.DeepEqual(expected, second) {
		t.Errorf("expected %v, and got %v", expected, second)
	}
}

func TestGetAdaptersGivesEachComponent(t *testing.T) {
	t.Parallel()

	path := fixtures.WriteFileFixture(
		t,
		t.TempDir(),
		"parity.json",
		`{`+pin+`, "components": [], "adapters": {"cache": ["file"], "view": []}}`,
	)
	read := manifest.NewManifest(path)
	expected := map[string][]string{"cache": {"file"}, "view": {}}

	// A caller that changes its map changes no later result.
	for range 2 {
		actual, err := read.GetAdapters()
		if err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(expected, actual) {
			t.Errorf("expected %v, and got %v", expected, actual)
		}

		actual["cache"][0] = ""

		delete(actual, "view")
	}

	_, err := manifest.NewManifest("/absent").GetAdapters()

	fixtures.AssertErrorFixture(t, err, "Cannot read `/absent`: no such file or directory")
}
