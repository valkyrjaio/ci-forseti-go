/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package support

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/throwable/exception"
)

// CopyToTemporaryDirectory copies a file to a new directory of its own under a
// parent directory, and returns the path of the copy.
func CopyToTemporaryDirectory(source string, parent string) (string, error) {
	contents, err := os.ReadFile(source) //nolint:gosec // The caller names the file to copy.
	if err != nil {
		return "", newUnreadableError(source, getReadReason(err))
	}

	directory, err := os.MkdirTemp(parent, "valkyrja-vector-")
	if err != nil {
		return "", newCopyError(source, parent, err)
	}

	target := filepath.Join(directory, filepath.Base(source))

	err = writeFile(target, contents, 0o600)
	if err != nil {
		return "", newCopyError(source, target, err)
	}

	return target, nil
}

// writeFile writes the copy. Only a file system that fails can fail the write,
// because the directory is new, so a test replaces this variable.
var writeFile = os.WriteFile

// newCopyError builds the error for a copy that cannot be made.
func newCopyError(source string, target string, err error) error {
	return exception.NewVectorDefectError(fmt.Sprintf("Cannot copy `%s` to `%s`: %s", source, target, getReadReason(err)))
}
