/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package fixtures

import (
	"os"
	"path/filepath"
	"testing"
)

// WriteFileFixture writes a file under a directory, with each parent directory,
// and returns its path.
func WriteFileFixture(t *testing.T, directory string, name string, contents string) string {
	t.Helper()

	path := filepath.Join(directory, name)

	err := os.MkdirAll(filepath.Dir(path), 0o750)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(path, []byte(contents), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	return path
}

// AssertErrorFixture checks the exact message of an error.
func AssertErrorFixture(t *testing.T, err error, expected string) {
	t.Helper()

	if err == nil {
		t.Fatalf("expected the error %q, and got none", expected)
	}

	if err.Error() != expected {
		t.Errorf("expected the error %q, and got %q", expected, err.Error())
	}
}
