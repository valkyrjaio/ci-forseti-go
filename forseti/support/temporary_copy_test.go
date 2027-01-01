/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package support

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures"
)

func TestEachCopyHasADirectoryOfItsOwn(t *testing.T) {
	t.Parallel()

	parent := t.TempDir()
	source := fixtures.WriteFileFixture(t, t.TempDir(), "letter.txt", "Hello")
	copies := map[string]bool{source: true}

	for range 2 {
		target, err := CopyToTemporaryDirectory(source, parent)
		if err != nil {
			t.Fatal(err)
		}

		contents, err := os.ReadFile(target)
		if err != nil {
			t.Fatal(err)
		}

		if string(contents) != "Hello" {
			t.Errorf("expected the content of the source, and got %q", contents)
		}

		if filepath.Base(target) != "letter.txt" || filepath.Dir(filepath.Dir(target)) != parent {
			t.Errorf("expected letter.txt in a directory under %s, and got %s", parent, target)
		}

		if copies[target] {
			t.Errorf("expected a path of its own, and got %s twice", target)
		}

		copies[target] = true
	}
}

func TestACopyReportsASourceItCannotRead(t *testing.T) {
	t.Parallel()

	source := filepath.Join(t.TempDir(), "absent.txt")

	_, err := CopyToTemporaryDirectory(source, t.TempDir())

	fixtures.AssertErrorFixture(t, err, "Cannot read `"+source+"`: no such file or directory")
}

func TestACopyReportsAParentThatDoesNotExist(t *testing.T) {
	t.Parallel()

	source := fixtures.WriteFileFixture(t, t.TempDir(), "letter.txt", "Hello")
	parent := filepath.Join(t.TempDir(), "absent")

	_, err := CopyToTemporaryDirectory(source, parent)

	fixtures.AssertErrorFixture(t, err, "Cannot copy `"+source+"` to `"+parent+"`: no such file or directory")
}

// This test replaces a variable of the package, so it cannot run in parallel.
func TestACopyReportsAWriteThatFails(t *testing.T) { //nolint:paralleltest // See above.
	source := fixtures.WriteFileFixture(t, t.TempDir(), "letter.txt", "Hello")
	target := ""

	writeFile = func(name string, _ []byte, _ os.FileMode) error {
		target = name

		return errors.New("the disk is full")
	}

	defer func() { writeFile = os.WriteFile }()

	_, err := CopyToTemporaryDirectory(source, t.TempDir())

	fixtures.AssertErrorFixture(t, err, "Cannot copy `"+source+"` to `"+target+"`: the disk is full")
}
