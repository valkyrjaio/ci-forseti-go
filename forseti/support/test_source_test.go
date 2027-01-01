/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package support_test

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
)

func TestGetTestFilesGivesWhatGoTests(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()
	expected := []string{
		"a_test.go",
		"fixtures/mail/smtp_fixture.go",
		"fixtures/mail_fixture.go",
		"http/b_test.go",
	}
	others := []string{
		".worktrees/a/a_test.go",
		"_old/a_test.go",
		"_a_test.go",
		"http/b.go",
		"http/notes.md",
		"fixtures/notes.md",
		"testdata/a_test.go",
		"tool/go.mod",
		"tool/a_test.go",
		"vendor/a_test.go",
	}

	// No machine sets the tag, and no machine runs the files of two systems.
	fixtures.WriteFileFixture(t, directory, "tag_test.go", "//go:build forseti_absent\n\npackage a_test\n")
	fixtures.WriteFileFixture(t, directory, "system_test.go", "//go:build windows && linux\n\npackage a_test\n")
	fixtures.WriteFileFixture(t, directory, "a_"+getOtherSystem()+"_test.go", "package a_test\n")
	fixtures.WriteFileFixture(t, directory, "fixtures/tag_fixture.go", "//go:build forseti_absent\n\npackage fixtures\n")

	for _, name := range append(others, expected...) {
		fixtures.WriteFileFixture(t, directory, name, "package a\n")
	}

	assertTestFiles(t, directory, expected)
	assertTestFiles(t, filepath.Join(directory, "fixtures"), []string{"mail/smtp_fixture.go", "mail_fixture.go"})
	// The caller names this directory, so its own name and its go.mod do not count.
	assertTestFiles(t, filepath.Join(directory, "tool"), []string{"a_test.go"})
}

// getOtherSystem returns an operating system that does not run this test.
func getOtherSystem() string {
	if runtime.GOOS == "windows" {
		return "linux"
	}

	return "windows"
}

// assertTestFiles checks the test files of a directory, relative to it.
func assertTestFiles(t *testing.T, directory string, expected []string) {
	t.Helper()

	files, err := support.GetTestFiles(directory)
	if err != nil {
		t.Fatal(err)
	}

	actual := make([]string, 0, len(files))

	for _, file := range files {
		relative, err := filepath.Rel(directory, file)
		if err != nil {
			t.Fatal(err)
		}

		actual = append(actual, filepath.ToSlash(relative))
	}

	if !slices.Equal(expected, actual) {
		t.Errorf("expected %q, and got %q", expected, actual)
	}
}

func TestGetTestFilesReportsADirectoryItCannotRead(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "absent")

	_, err := support.GetTestFiles(path)

	fixtures.AssertErrorFixture(t, err, "Cannot read `"+path+"`: it is not a readable directory")
}

func TestGetTestFilesReportsANestedDirectoryItCannotRead(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()
	nested := filepath.Join(directory, "nested")

	err := os.Mkdir(nested, 0)
	if err != nil {
		t.Fatal(err)
	}

	if os.Geteuid() == 0 {
		t.Skip("root reads every directory")
	}

	_, err = support.GetTestFiles(directory)

	fixtures.AssertErrorFixture(t, err, "Cannot read `"+nested+"`: it is not a readable directory")
}

func TestGetLiteralArguments(t *testing.T) {
	t.Parallel()

	const operation = "mail.send"

	tests := map[string]struct {
		source   string
		expected []string
	}{
		"a method":                    {`loader.GetCases("mail.send", directory)`, []string{operation}},
		"a function of a package":     {`fixtures.RunVectors(t, "mail.send", run)`, []string{operation}},
		"a function":                  {`RunVectors(t, "mail.send", run)`, []string{operation}},
		"a type argument":             {`RunVectors[int](t, "mail.send", run)`, []string{operation}},
		"two type arguments":          {`fixtures.RunVectors[int, string](t, "mail.send", run)`, []string{operation}},
		"a raw string":                {"RunVectors(t, `mail.send`, run)", []string{operation}},
		"an escape":                   {`RunVectors(t, "mail\x2esend", run)`, []string{operation}},
		"a string on its own line":    {"RunVectors(\n\tt,\n\t// The operation\n\t\"mail.send\",\n\trun,\n)", []string{operation}},
		"a call inside a call":        {`RunVectors(t, "a", func() { GetCases("b") })`, []string{"a", "b"}},
		"a call inside another call":  {`check(GetCases("a"), GetCases("b"))`, []string{"a", "b"}},
		"a comment":                   {`// GetCases("mail.send")`, []string{}},
		"a string that holds a call":  {"print(`GetCases(\"mail.send\")`)", []string{}},
		"another function":            {`loader.GetFixture("mail.send", "a.json")`, []string{}},
		"another position":            {`RunVectors("mail.send", t)`, []string{}},
		"too few arguments":           {`RunVectors(t)`, []string{}},
		"a joined string":             {`GetCases("mail." + name)`, []string{}},
		"a constant":                  {`GetCases(operation)`, []string{}},
		"a literal that is no string": {`GetCases('a')`, []string{}},
		"a name that is no call":      {`run := GetCases`, []string{}},
		"a call of the result of one": {`create()("mail.send")`, []string{}},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			path := fixtures.WriteFileFixture(
				t,
				t.TempDir(),
				"a_test.go",
				"package a_test\n\nfunc TestA(t *testing.T) {\n"+test.source+"\n}\n",
			)

			actual, err := support.GetLiteralArguments(path, map[string]int{"GetCases": 0, "RunVectors": 1})
			if err != nil {
				t.Fatal(err)
			}

			if !slices.Equal(test.expected, actual) {
				t.Errorf("expected %q, and got %q", test.expected, actual)
			}
		})
	}
}

func TestGetLiteralArgumentsReportsAFileItCannotRead(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()
	absent := filepath.Join(directory, "absent_test.go")
	broken := fixtures.WriteFileFixture(t, directory, "broken_test.go", "package a_test\n\nfunc {")

	_, err := support.GetLiteralArguments(absent, nil)

	fixtures.AssertErrorFixture(t, err, "Cannot read `"+absent+"`: no such file or directory")

	_, err = support.GetLiteralArguments(broken, nil)

	if expected := "Cannot read `" + broken + "`: 3:6: expected 'IDENT', found '{'"; err == nil || !strings.HasPrefix(err.Error(), expected) {
		t.Errorf("expected the error %q, and got %v", expected, err)
	}
}

func TestAFileThatCannotBeReadStaysInTheList(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()

	// No user can read a link to a file that does not exist.
	err := os.Symlink(filepath.Join(directory, "absent"), filepath.Join(directory, "linked_test.go"))
	if err != nil {
		t.Fatal(err)
	}

	assertTestFiles(t, directory, []string{"linked_test.go"})
}
