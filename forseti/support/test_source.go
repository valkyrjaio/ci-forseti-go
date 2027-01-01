/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package support

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// fixturesName is the name of a package that holds test support.
const fixturesName = "fixtures"

// GetTestFiles returns the path of each test file under a directory, and of each
// Go file in a `fixtures` package. It leaves out each name that starts with `.` or
// `_`, `testdata`, `vendor`, another module, and a file whose build constraints do
// not match, because `go test ./...` runs none of them.
func GetTestFiles(directory string) ([]string, error) {
	return getTestFiles(directory, filepath.Base(directory) == fixturesName)
}

// GetLiteralArguments returns the literal string that a Go file passes to each
// call of some functions. The map gives the position of that argument, by the
// name of the function.
func GetLiteralArguments(path string, positions map[string]int) ([]string, error) {
	contents, err := os.ReadFile(path) //nolint:gosec // The caller names the file to read.
	if err != nil {
		return nil, newUnreadableError(path, getReadReason(err))
	}

	// The empty name keeps the path out of the reason, because the message names it.
	file, err := parser.ParseFile(token.NewFileSet(), "", contents, parser.SkipObjectResolution)
	if err != nil {
		return nil, newUnreadableError(path, err.Error())
	}

	arguments := []string{}

	ast.Inspect(file, func(node ast.Node) bool {
		call, isCall := node.(*ast.CallExpr)
		if !isCall {
			return true
		}

		position, isNamed := positions[getFunctionName(call.Fun)]
		if !isNamed || position >= len(call.Args) {
			return true
		}

		if literal, isLiteral := call.Args[position].(*ast.BasicLit); isLiteral && literal.Kind == token.STRING {
			// The parser accepts only a literal that Unquote can read.
			argument, _ := strconv.Unquote(literal.Value)
			arguments = append(arguments, argument)
		}

		return true
	})

	return arguments, nil
}

// getTestFiles returns the test files under a directory. Every Go file counts in
// a `fixtures` package and under it.
func getTestFiles(directory string, isFixtures bool) ([]string, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, newUnreadableError(directory, "it is not a readable directory")
	}

	files := []string{}

	for _, entry := range entries {
		path := filepath.Join(directory, entry.Name())

		switch {
		case entry.IsDir() && !isIgnoredDirectory(path):
			nested, err := getTestFiles(path, isFixtures || entry.Name() == fixturesName)
			if err != nil {
				return nil, err
			}

			files = append(files, nested...)
		case !entry.IsDir() && isTestFile(directory, entry.Name(), isFixtures):
			files = append(files, path)
		}
	}

	return files, nil
}

// isIgnoredDirectory reports whether `go test ./...` leaves out a directory.
// Another module has a go.mod of its own.
func isIgnoredDirectory(path string) bool {
	name := filepath.Base(path)

	return strings.HasPrefix(name, ".") ||
		strings.HasPrefix(name, "_") ||
		name == "testdata" ||
		name == "vendor" ||
		IsFile(filepath.Join(path, "go.mod"))
}

// isTestFile reports whether a file is part of the tests that run.
func isTestFile(directory string, name string, isFixtures bool) bool {
	if !strings.HasSuffix(name, "_test.go") && (!isFixtures || !strings.HasSuffix(name, ".go")) {
		return false
	}

	// A file that cannot be read stays in the list, so its reader reports it.
	isMatch, err := build.Default.MatchFile(directory, name)

	return isMatch || err != nil
}

// getFunctionName returns the name of the function or the method that a call
// names, and an empty text for any other call.
func getFunctionName(function ast.Expr) string {
	switch typed := function.(type) {
	case *ast.Ident:
		return typed.Name
	case *ast.SelectorExpr:
		return typed.Sel.Name
	case *ast.IndexExpr:
		// One explicit type argument, as in `RunVectors[int](…)`.
		return getFunctionName(typed.X)
	case *ast.IndexListExpr:
		return getFunctionName(typed.X)
	default:
		return ""
	}
}
