/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package checkout reads a checkout of Forseti.
package checkout

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/throwable/exception"
)

// PathVariable names the environment variable that holds the path of a checkout.
const PathVariable = "VALKYRJA_VECTORS_PATH"

type Checkout struct {
	path        string
	environment []string
}

// NewCheckout creates a checkout from the path of a Forseti checkout, and the
// environment that git gets. A nil environment is the one of the process.
func NewCheckout(path string, environment []string) *Checkout {
	return &Checkout{path: path, environment: environment}
}

// NewCheckoutFromEnvironment creates a checkout from the path that an
// environment holds. Each entry has the form `key=value`. A nil environment is
// the one of the process.
func NewCheckoutFromEnvironment(environment []string) (*Checkout, error) {
	path := getVariable(environment, PathVariable)

	if path == "" || !isDirectory(filepath.Join(path, "component")) {
		return nil, exception.NewVectorDefectError(
			"Set " + PathVariable + " to the absolute path of a checkout of Forseti at the pinned revision",
		)
	}

	return NewCheckout(path, environment), nil
}

// GetPath returns the path of the checkout.
func (c *Checkout) GetPath() string {
	return c.path
}

// GetEnvironment returns the environment that git gets, and nil for the one of
// the process.
func (c *Checkout) GetEnvironment() []string {
	return c.environment
}

// getVariable returns the value of a variable, and an empty text where the
// environment does not hold it.
func getVariable(environment []string, name string) string {
	// The test cache of Go records os.Getenv and not os.Environ, so only
	// os.Getenv makes a changed variable run the tests again.
	if environment == nil {
		return os.Getenv(name)
	}

	value := ""

	// A process reads the last entry of a name that the environment holds twice.
	for _, entry := range environment {
		if text, found := strings.CutPrefix(entry, name+"="); found {
			value = text
		}
	}

	return value
}

// isDirectory reports whether a path names a directory.
func isDirectory(path string) bool {
	info, err := os.Stat(path)

	return err == nil && info.IsDir()
}
