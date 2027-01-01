/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package support_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
)

func TestAPathIsAFileOrADirectoryOrNeither(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()
	file := fixtures.WriteFileFixture(t, directory, "a.json", "")

	if !support.IsDirectory(directory) || support.IsFile(directory) {
		t.Errorf("expected %s to be only a directory", directory)
	}

	if support.IsDirectory(file) || !support.IsFile(file) {
		t.Errorf("expected %s to be only a file", file)
	}

	absent := filepath.Join(directory, "absent")
	if support.IsDirectory(absent) || support.IsFile(absent) {
		t.Errorf("expected %s to be neither", absent)
	}
}

func TestGetNamesAreInOrder(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()

	for _, name := range []string{"é", "c/d", "a.json", "B", ".hidden"} {
		fixtures.WriteFileFixture(t, directory, name, "")
	}

	actual, err := support.GetNames(directory)
	if err != nil {
		t.Fatal(err)
	}

	if expected := []string{".hidden", "B", "a.json", "c", "é"}; !slices.Equal(expected, actual) {
		t.Errorf("expected %q, and got %q", expected, actual)
	}
}

func TestGetNamesReportsADirectoryItCannotRead(t *testing.T) {
	t.Parallel()

	path := fixtures.WriteFileFixture(t, t.TempDir(), "a.json", "")

	_, err := support.GetNames(path)

	fixtures.AssertErrorFixture(t, err, "Cannot read `"+path+"`: it is not a readable directory")
}
