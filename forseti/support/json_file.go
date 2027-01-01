/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package support reads files, values and variables for the other packages.
package support

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"unicode/utf8"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/throwable/exception"
)

// ReadJSONMap reads a file that holds one JSON map, and keeps each number as
// the file writes it.
func ReadJSONMap(path string) (map[string]any, error) {
	contents, err := os.ReadFile(path) //nolint:gosec // The caller names the file to read.
	if err != nil {
		return nil, newUnreadableError(path, getReadReason(err))
	}

	// The decoder replaces an invalid byte with U+FFFD and reports no error.
	if !utf8.Valid(contents) {
		return nil, newUnreadableError(path, "it is not valid UTF-8")
	}

	decoder := json.NewDecoder(bytes.NewReader(contents))
	decoder.UseNumber()

	var value any

	err = decoder.Decode(&value)
	if err != nil {
		return nil, newUnreadableError(path, err.Error())
	}

	// Decode stops after the first value, so a second read must find the end.
	_, err = decoder.Token()
	if !errors.Is(err, io.EOF) {
		return nil, newUnreadableError(path, "it holds more than one value")
	}

	data, isMap := value.(map[string]any)
	if !isMap {
		return nil, newUnreadableError(path, "it holds no map")
	}

	return data, nil
}

// getReadReason returns the reason of a failed read without the path, which the
// message names already.
func getReadReason(err error) string {
	if pathError, isPathError := errors.AsType[*fs.PathError](err); isPathError {
		return pathError.Err.Error()
	}

	return err.Error()
}

// newUnreadableError builds the error for a file that holds no usable map.
func newUnreadableError(path string, reason string) error {
	return exception.NewVectorDefectError(fmt.Sprintf("Cannot read `%s`: %s", path, reason))
}
