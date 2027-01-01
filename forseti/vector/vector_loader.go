/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package vector loads the cases of the test vectors.
package vector

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/checkout"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/manifest"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/throwable/exception"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector/data"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector/factory"
)

// fixtureKey is the only key of a map that refers to a fixture.
const fixtureKey = "fixture"

type VectorLoader struct {
	checkout *checkout.Checkout
	manifest *manifest.Manifest
}

// NewVectorLoader creates a loader for a checkout and a manifest.
func NewVectorLoader(checkout *checkout.Checkout, manifest *manifest.Manifest) *VectorLoader {
	return &VectorLoader{checkout: checkout, manifest: manifest}
}

// GetCases returns the cases of one operation, in the order of the file. It
// writes a copy of each fixture that an input refers to under the directory, and
// the caller removes the directory.
func (l *VectorLoader) GetCases(operation string, directory string) ([]data.VectorCase, error) {
	component, _, _ := strings.Cut(operation, ".")

	components, componentsErr := l.manifest.GetDeclaredComponents()
	adapters, adaptersErr := l.manifest.GetDeclaredAdapters(component)

	// Both getters read the one manifest, so both give the same error.
	err := cmp.Or(componentsErr, adaptersErr)
	if err != nil {
		return nil, err
	}

	file, err := l.getFile(operation, slices.Contains(components, component))
	if err != nil {
		return nil, err
	}

	if file.Adapter != nil && !slices.Contains(adapters, *file.Adapter) {
		return nil, newUndeclaredAdapterError(operation, component, *file.Adapter)
	}

	for index := range file.Cases {
		input, err := l.copyFixtures(component, file.Cases[index].Input, directory)
		if err != nil {
			return nil, err
		}

		file.Cases[index].Input = input
	}

	return file.Cases, nil
}

// GetFixture returns the path of a fixture file or directory of a component, for
// a test that only reads it.
func (l *VectorLoader) GetFixture(component string, fixture string) (string, error) {
	path := filepath.Join(l.checkout.GetPath(), "component", component, "fixtures", fixture)

	_, err := os.Stat(path)
	if err != nil {
		return "", exception.NewVectorDefectError(
			fmt.Sprintf("The fixture `%s` of the component `%s` does not exist", fixture, component),
		)
	}

	return path, nil
}

// GetKnownComponents returns each component that has a `vectors/` directory, in
// order.
func (l *VectorLoader) GetKnownComponents() ([]string, error) {
	directory := filepath.Join(l.checkout.GetPath(), "component")

	names, err := support.GetNames(directory)
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(names, func(name string) bool {
		return !support.IsDirectory(filepath.Join(directory, name, "vectors"))
	}), nil
}

// GetUnknownAdapters returns each declared adapter that no vector file of its
// component names, as `component.name`, in order.
func (l *VectorLoader) GetUnknownAdapters() ([]string, error) {
	declared, manifestErr := l.manifest.GetAdapters()
	known, checkoutErr := l.GetKnownComponents()

	err := cmp.Or(manifestErr, checkoutErr)
	if err != nil {
		return nil, err
	}

	unknown := []string{}

	// A sorted walk reports the same broken vector file on each run.
	for _, component := range slices.Sorted(maps.Keys(declared)) {
		named := map[string]bool{}

		if slices.Contains(known, component) {
			files, err := l.getFiles(component)
			if err != nil {
				return nil, err
			}

			for _, file := range files {
				if file.Adapter != nil {
					named[*file.Adapter] = true
				}
			}
		}

		for _, adapter := range declared[component] {
			if !named[adapter] {
				unknown = append(unknown, component+"."+adapter)
			}
		}
	}

	slices.Sort(unknown)

	return unknown, nil
}

// GetOperations returns the operations of one component that the port consumes,
// in order.
func (l *VectorLoader) GetOperations(component string) ([]string, error) {
	declared, err := l.manifest.GetDeclaredAdapters(component)
	if err != nil {
		return nil, err
	}

	files, err := l.getFiles(component)
	if err != nil {
		return nil, err
	}

	operations := []string{}

	for operation, file := range files {
		if file.Adapter == nil || slices.Contains(declared, *file.Adapter) {
			operations = append(operations, operation)
		}
	}

	slices.Sort(operations)

	return operations, nil
}

// getFiles reads and checks each vector file of a component, by operation.
func (l *VectorLoader) getFiles(component string) (map[string]*data.VectorFile, error) {
	names, err := support.GetNames(filepath.Join(l.checkout.GetPath(), "component", component, "vectors"))
	if err != nil {
		return nil, err
	}

	files := make(map[string]*data.VectorFile, len(names))

	for _, name := range names {
		operation, isVector := strings.CutSuffix(component+"."+name, ".json")
		if !isVector {
			continue
		}

		// The caller uses no case, so no case needs to know whether the manifest declares it.
		file, err := l.getFile(operation, false)
		if err != nil {
			return nil, err
		}

		files[operation] = file
	}

	return files, nil
}

// getFile reads and checks the vector file of an operation.
func (l *VectorLoader) getFile(operation string, declared bool) (*data.VectorFile, error) {
	component, name, _ := strings.Cut(operation, ".")
	path := filepath.Join(l.checkout.GetPath(), "component", component, "vectors", name+".json")

	if !support.IsFile(path) {
		return nil, exception.NewVectorDefectError("No vectors exist for the operation `" + operation + "`")
	}

	values, err := support.ReadJSONMap(path)
	if err != nil {
		return nil, err
	}

	return factory.NewVectorFileFromMap(operation, values, declared)
}

// copyFixtures replaces each fixture reference in a value with the path of a copy
// of its own.
func (l *VectorLoader) copyFixtures(component string, value any, directory string) (any, error) {
	switch typed := value.(type) {
	case map[string]any:
		if fixture, found := typed[fixtureKey]; found && len(typed) == 1 {
			return l.copyFixture(component, fixture, directory)
		}

		// A sorted walk reports the same reference on each run.
		for _, key := range slices.Sorted(maps.Keys(typed)) {
			copied, err := l.copyFixtures(component, typed[key], directory)
			if err != nil {
				return nil, err
			}

			typed[key] = copied
		}
	case []any:
		for index, item := range typed {
			copied, err := l.copyFixtures(component, item, directory)
			if err != nil {
				return nil, err
			}

			typed[index] = copied
		}
	}

	return value, nil
}

// copyFixture copies the fixture that a reference names, and returns the path of
// the copy.
func (l *VectorLoader) copyFixture(component string, reference any, directory string) (string, error) {
	fixture, isString := reference.(string)
	if !isString {
		return "", newNoFileError(component, support.GetValueText(reference))
	}

	source, err := l.GetFixture(component, fixture)
	if err != nil {
		return "", err
	}

	if !support.IsFile(source) {
		return "", newNoFileError(component, fixture)
	}

	return support.CopyToTemporaryDirectory(source, directory)
}

// newUndeclaredAdapterError builds the error for a vector file whose adapter the
// manifest does not declare.
func newUndeclaredAdapterError(operation string, component string, adapter string) error {
	return exception.NewVectorDefectError(fmt.Sprintf(
		"The operation `%s` needs the adapter `%s`, and parity.json does not declare it for `%s`",
		operation,
		adapter,
		component,
	))
}

// newNoFileError builds the error for a fixture reference that names no file.
func newNoFileError(component string, fixture string) error {
	return exception.NewVectorDefectError(
		fmt.Sprintf("The fixture `%s` of the component `%s` is not a file", fixture, component),
	)
}
