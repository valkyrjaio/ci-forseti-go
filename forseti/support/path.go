/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package support

import "os"

// IsDirectory reports whether a path names a directory.
func IsDirectory(path string) bool {
	info, err := os.Stat(path)

	return err == nil && info.IsDir()
}

// IsFile reports whether a path names a file.
func IsFile(path string) bool {
	info, err := os.Stat(path)

	return err == nil && info.Mode().IsRegular()
}

// GetNames returns the name of each entry of a directory, in order.
func GetNames(directory string) ([]string, error) {
	// ReadDir gives the entries in the order of their names.
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, newUnreadableError(directory, "it is not a readable directory")
	}

	names := make([]string, 0, len(entries))

	for _, entry := range entries {
		names = append(names, entry.Name())
	}

	return names, nil
}
