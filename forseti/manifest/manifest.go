/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package manifest reads the parity.json of a repository.
package manifest

import (
	"regexp"
	"slices"
	"sync"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/throwable/exception"
)

const (
	vectorsKey          = "vectors"
	componentsKey       = "components"
	adaptersKey         = "adapters"
	unbuiltProvidersKey = "unbuiltProviders"
)

var knownKeys = []string{vectorsKey, componentsKey, adaptersKey, unbuiltProvidersKey}

var revisionPattern = regexp.MustCompile(`\A[0-9a-f]{40}\z`)

type manifestData struct {
	revision         string
	components       []string
	adapters         map[string][]string
	unbuiltProviders []string
}

type Manifest struct {
	// getData reads the file on the first call, and gives the same result to each later one.
	getData func() (*manifestData, error)
}

// NewManifest creates a manifest from the path of a parity.json. Each getter
// returns an error where the file is not valid.
func NewManifest(path string) *Manifest {
	return &Manifest{
		getData: sync.OnceValues(func() (*manifestData, error) { return readManifest(path) }),
	}
}

// GetPinnedRevision returns the Forseti revision that the manifest pins.
func (m *Manifest) GetPinnedRevision() (string, error) {
	data, err := m.getData()
	if err != nil {
		return "", err
	}

	return data.revision, nil
}

// GetDeclaredComponents returns the components that the manifest declares.
func (m *Manifest) GetDeclaredComponents() ([]string, error) {
	data, err := m.getData()
	if err != nil {
		return nil, err
	}

	return slices.Clone(data.components), nil
}

// GetDeclaredAdapters returns the adapters that the manifest declares for a
// component.
func (m *Manifest) GetDeclaredAdapters(component string) ([]string, error) {
	data, err := m.getData()
	if err != nil {
		return nil, err
	}

	return slices.Clone(data.adapters[component]), nil
}

// GetAdapters returns the adapters that the manifest declares, by component.
func (m *Manifest) GetAdapters() (map[string][]string, error) {
	data, err := m.getData()
	if err != nil {
		return nil, err
	}

	adapters := make(map[string][]string, len(data.adapters))

	for component, names := range data.adapters {
		adapters[component] = slices.Clone(names)
	}

	return adapters, nil
}

// GetUnbuiltProviders returns the providers that the manifest lists as not
// built.
func (m *Manifest) GetUnbuiltProviders() ([]string, error) {
	data, err := m.getData()
	if err != nil {
		return nil, err
	}

	return slices.Clone(data.unbuiltProviders), nil
}

// readManifest reads and checks a parity.json.
func readManifest(path string) (*manifestData, error) {
	data, err := support.ReadJSONMap(path)
	if err != nil {
		return nil, err
	}

	if unknown, found := support.GetUnknownKey(data, knownKeys); found {
		return nil, newInvalidError("it holds the unknown key `" + unknown + "`")
	}

	revision, isString := data[vectorsKey].(string)
	if !isString || !revisionPattern.MatchString(revision) {
		return nil, newInvalidError("`vectors` must be a full commit SHA")
	}

	components, isList := support.GetStrings(data[componentsKey])
	if !isList {
		return nil, newInvalidError("`components` must be a list of names")
	}

	adapters, isMap := getAdapters(data)
	if !isMap {
		return nil, newInvalidError("`adapters` must map each component to a list of names")
	}

	unbuiltProviders, isList := getOptionalStrings(data, unbuiltProvidersKey)
	if !isList {
		return nil, newInvalidError("`unbuiltProviders` must be a list of names")
	}

	return &manifestData{
		revision:         revision,
		components:       components,
		adapters:         adapters,
		unbuiltProviders: unbuiltProviders,
	}, nil
}

// getAdapters returns the adapters of each component, and reports whether the
// manifest holds them in the right shape.
func getAdapters(data map[string]any) (map[string][]string, bool) {
	adapters := map[string][]string{}

	value, found := data[adaptersKey]
	if !found {
		return adapters, true
	}

	names, isMap := support.GetMap(value)

	for component, list := range names {
		adapterNames, isList := support.GetStrings(list)
		if !isList {
			return nil, false
		}

		adapters[component] = adapterNames
	}

	return adapters, isMap
}

// getOptionalStrings returns the list of a key, and an empty list where the
// manifest does not hold the key.
func getOptionalStrings(data map[string]any, key string) ([]string, bool) {
	value, found := data[key]
	if !found {
		return []string{}, true
	}

	return support.GetStrings(value)
}

// newInvalidError builds the error for a manifest that is not valid.
func newInvalidError(reason string) error {
	return exception.NewVectorDefectError("parity.json is not valid: " + reason)
}
