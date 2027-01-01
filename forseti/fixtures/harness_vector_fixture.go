/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package fixtures holds what the tests of the harness share. It uses no code
// of the harness, so a defect there cannot hide from its own tests.
package fixtures

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// HarnessVectorFixture is one case of the vectors of the harness itself.
type HarnessVectorFixture struct {
	ID     string         `json:"id"`
	Input  map[string]any `json:"input"`
	Expect map[string]any `json:"expect"`
}

// GetHarnessPath returns the path of a file or directory in
// `test-vector-harness/`.
func GetHarnessPath(t *testing.T, path string) string {
	t.Helper()

	checkout := os.Getenv("VALKYRJA_VECTORS_PATH")
	if checkout == "" {
		t.Fatal("set VALKYRJA_VECTORS_PATH to a checkout of Forseti at the revision that parity.json pins")
	}

	return filepath.Join(checkout, "test-vector-harness", path)
}

// RunHarnessVectors runs each case of one vector file as a subtest.
func RunHarnessVectors(t *testing.T, name string, run func(t *testing.T, vector HarnessVectorFixture)) {
	t.Helper()

	contents, err := os.ReadFile(GetHarnessPath(t, filepath.Join("vectors", name+".json")))
	if err != nil {
		t.Fatal(err)
	}

	decoder := json.NewDecoder(bytes.NewReader(contents))
	decoder.UseNumber()

	var file struct {
		Cases []HarnessVectorFixture `json:"cases"`
	}

	err = decoder.Decode(&file)
	if err != nil {
		t.Fatal(err)
	}

	if len(file.Cases) == 0 {
		t.Fatalf("the vector file %s holds no case", name)
	}

	for _, vector := range file.Cases {
		t.Run(vector.ID, func(t *testing.T) {
			t.Parallel()

			run(t, vector)
		})
	}
}

// AssertHarnessDefect checks that an error and a case agree that the load is a
// defect, and that the message holds each text of the case.
func AssertHarnessDefect(t *testing.T, vector HarnessVectorFixture, err error) {
	t.Helper()

	if vector.Expect["status"] != "defect" {
		t.Fatalf("expected the status %v, and got the error: %v", vector.Expect["status"], err)
	}

	texts, _ := vector.Expect["messageContains"].([]any)
	if len(texts) == 0 {
		t.Fatal("the case of a defect names no text of its message")
	}

	for _, text := range texts {
		expected, _ := text.(string)
		if expected == "" || !strings.Contains(err.Error(), expected) {
			t.Errorf("expected the message to hold %q, and it is %q", expected, err.Error())
		}
	}
}
