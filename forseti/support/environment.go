/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package support

import (
	"os"
	"strings"
)

// GetVariable returns the value of a variable, and an empty text where the
// environment does not hold it. Each entry has the form `key=value`. A nil
// environment is the one of the process.
func GetVariable(environment []string, name string) string {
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
