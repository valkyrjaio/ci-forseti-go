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
	"reflect"
	"runtime"
	"slices"
	"strings"
)

type CodeTrees struct {
	// source is the import path that each package of the code under test starts with.
	source string

	// harness is the import path that each package of this module starts with.
	harness string
}

// NewCodeTrees creates the trees of a repository from the import path that each
// of its packages starts with.
func NewCodeTrees(source string) *CodeTrees {
	return &CodeTrees{
		source:  source,
		harness: path.Dir(reflect.TypeFor[CodeTrees]().PkgPath()),
	}
}

// IsRaisedByTests reports whether the tests raised a panic, from its frames with
// the innermost first. The first frame in a tree decides. A panic with no such
// frame counts as one of the tests, because that fails the build.
func (c *CodeTrees) IsRaisedByTests(frames []runtime.Frame) bool {
	for _, frame := range frames {
		directory, isInSource := getDirectory(frame, c.source)
		isInTests := strings.HasSuffix(frame.File, "_test.go") || isInSource && isInFixtures(directory)

		switch {
		case c.isInHarness(frame):
			continue
		case isInTests:
			return true
		case isInSource:
			return false
		}
	}

	return true
}

// isInHarness reports whether a frame is in the code of this package, and not in
// the tests of it.
func (c *CodeTrees) isInHarness(frame runtime.Frame) bool {
	directory, isInModule := getDirectory(frame, c.harness)

	return isInModule && !isInFixtures(directory) && !strings.HasSuffix(frame.File, "_test.go")
}

func isInFixtures(directory string) bool {
	return slices.Contains(strings.Split(directory, "/"), "fixtures")
}

// getDirectory returns the package of a frame relative to an import path, and
// reports whether the package is under that path.
func getDirectory(frame runtime.Frame, root string) (string, bool) {
	base := strings.LastIndex(frame.Function, "/") + 1
	name, _, _ := strings.Cut(frame.Function[base:], ".")

	// The runtime escapes a dot in the last element of an import path.
	importPath := frame.Function[:base] + strings.ReplaceAll(name, "%2e", ".")

	if importPath == root {
		return "", true
	}

	return strings.CutPrefix(importPath, root+"/")
}
