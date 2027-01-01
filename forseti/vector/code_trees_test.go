/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package vector_test

import (
	"path"
	"runtime"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector"
)

func TestTheFirstFrameInATreeDecides(t *testing.T) {
	t.Parallel()

	_, file, _, _ := runtime.Caller(0) //nolint:dogsled // Only the file names the directory.
	harness := path.Dir(path.Dir(file))

	const (
		app     = "/app"
		library = "/go/src/runtime/panic.go"
		source  = "/app/http/router.go"
		test    = "/app/http/router_test.go"
	)

	tests := map[string]struct {
		source        string
		files         []string
		raisedByTests bool
	}{
		"no frame":                     {app, nil, true},
		"no frame in a tree":           {app, []string{library}, true},
		"the source first":             {app, []string{library, source, test}, false},
		"the test first":               {app, []string{library, test, source}, true},
		"a file at the root":           {app, []string{"/app/run.go", test}, false},
		"a directory with a slash":     {app + "/", []string{source, test}, false},
		"a fixtures package":           {app, []string{"/app/http/fixtures/a.go", source}, true},
		"a package under fixtures":     {app, []string{"/app/fixtures/http/a.go", source}, true},
		"a file with the name":         {app, []string{"/app/http/fixtures", test}, false},
		"the fixtures of another root": {app, []string{"/other/fixtures/a.go", source}, false},
		"a name that starts the same":  {app, []string{"/application/run.go", test}, true},
		"the harness":                  {harness, []string{harness + "/support/a.go", harness + "/fixtures/a.go"}, true},
		"the harness around a source":  {"..", []string{harness + "/support/a.go"}, true},
		"a source in the harness":      {sampleSource, []string{harness + "/fixtures/source/a.go", test}, false},
		"a test of the harness":        {sampleSource, []string{file, harness + "/fixtures/source/a.go"}, true},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			frames := make([]runtime.Frame, 0, len(test.files))

			for _, file := range test.files {
				frames = append(frames, runtime.Frame{File: file})
			}

			if actual := vector.NewCodeTrees(test.source).IsRaisedByTests(frames); actual != test.raisedByTests {
				t.Errorf("expected %t, and got %t", test.raisedByTests, actual)
			}
		})
	}
}
