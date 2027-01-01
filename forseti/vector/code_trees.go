/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package vector

import (
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// testSuffix is the end of the name of each test file.
const testSuffix = "_test.go"

type CodeTrees struct {
	// source is the directory of the code under test, as a frame writes it.
	source string

	// harness is the directory of the code of this module, as a frame writes it.
	harness string
}

// NewCodeTrees creates the trees of a repository from the directory that holds the
// code under test. A relative directory starts at the file that calls this.
// With -trimpath, only a relative one agrees with the frames.
func NewCodeTrees(source string) *CodeTrees {
	// The compiler writes the files of both calls in one form, also with -trimpath,
	// so a frame needs no conversion.
	_, harness, _, _ := runtime.Caller(0) //nolint:dogsled // Only the file names the directory.
	_, caller, _, _ := runtime.Caller(1)  //nolint:dogsled // Only the file names the directory.

	directory := path.Clean(filepath.ToSlash(source))
	if !filepath.IsAbs(source) {
		directory = path.Join(path.Dir(caller), directory)
	}

	return &CodeTrees{source: directory, harness: path.Dir(path.Dir(harness))}
}

// IsRaisedByTests reports whether the tests raised a panic, from its frames with
// the innermost first. The first frame in a tree decides. A panic with no such
// frame counts as one of the tests, because that fails the build.
func (c *CodeTrees) IsRaisedByTests(frames []runtime.Frame) bool {
	for _, frame := range frames {
		// The compiler can give a closure the package of its caller, so only the file
		// names the tree.
		name, isInSource := strings.CutPrefix(frame.File, c.source+"/")
		isInTests := strings.HasSuffix(frame.File, testSuffix) || isInSource && isInFixtures(name)

		switch {
		case c.isInHarness(frame.File):
			continue
		case isInTests:
			return true
		case isInSource:
			return false
		}
	}

	return true
}

// isInHarness reports whether a file holds code of this package, and not a test
// of it.
func (c *CodeTrees) isInHarness(file string) bool {
	name, isInModule := strings.CutPrefix(file, c.harness+"/")

	return isInModule && !isInFixtures(name) && !strings.HasSuffix(name, testSuffix)
}

// isInFixtures reports whether a file is in a `fixtures` package, or under one.
func isInFixtures(name string) bool {
	return slices.Contains(strings.Split(path.Dir(name), "/"), "fixtures")
}
