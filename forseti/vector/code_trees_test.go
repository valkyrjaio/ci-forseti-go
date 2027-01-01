/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package vector_test

import (
	"runtime"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector"
)

func TestTheFirstFrameInATreeDecides(t *testing.T) {
	t.Parallel()

	const (
		app     = "example.com/app"
		harness = "github.com/valkyrjaio/ci-forseti-go/v27/forseti"
	)

	library := runtime.Frame{Function: "runtime.gopanic", File: "/go/src/runtime/panic.go"}
	source := runtime.Frame{Function: app + "/http.(*Router).Match", File: "/app/http/router.go"}
	test := runtime.Frame{Function: app + "/http_test.TestMatch.func1", File: "/app/http/router_test.go"}

	tests := map[string]struct {
		source        string
		frames        []runtime.Frame
		raisedByTests bool
	}{
		"no frame":                     {app, nil, true},
		"no frame in a tree":           {app, []runtime.Frame{library}, true},
		"the source first":             {app, []runtime.Frame{library, source, test}, false},
		"the test first":               {app, []runtime.Frame{library, test, source}, true},
		"the root package":             {app, []runtime.Frame{{Function: app + ".Run", File: "/app/run.go"}, test}, false},
		"a test inside the package":    {app, []runtime.Frame{{Function: app + "/http.TestA", File: "/app/http/a_test.go"}}, true},
		"a fixtures package":           {app, []runtime.Frame{{Function: app + "/http/fixtures.New", File: "/app/http/fixtures/a.go"}, source}, true},
		"a package under fixtures":     {app, []runtime.Frame{{Function: app + "/fixtures/http.New", File: "/app/fixtures/http/a.go"}, source}, true},
		"the fixtures of another root": {app, []runtime.Frame{{Function: "example.com/fixtures.New", File: "/a.go"}, source}, false},
		"a name that starts the same":  {app, []runtime.Frame{{Function: app + "lication.Run", File: "/application/run.go"}, test}, true},
		"a dot in the last element":    {"example.com/app.v2", []runtime.Frame{{Function: "example.com/app%2ev2.Run", File: "/run.go"}, test}, false},
		"the harness":                  {harness, []runtime.Frame{{Function: harness + "/support.GetMap", File: "/support/json_value.go"}}, true},
		"the harness before the source": {
			harness,
			[]runtime.Frame{
				{Function: harness + "/support.GetMap", File: "/support/json_value.go"},
				{Function: harness + "/fixtures.New", File: "/fixtures/a.go"},
			},
			true,
		},
		"a source tree in the fixtures of the harness": {
			harness + "/fixtures/source",
			[]runtime.Frame{{Function: harness + "/fixtures/source.PanicFixture", File: "/fixtures/source/a.go"}, test},
			false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if actual := vector.NewCodeTrees(test.source).IsRaisedByTests(test.frames); actual != test.raisedByTests {
				t.Errorf("expected %t, and got %t", test.raisedByTests, actual)
			}
		})
	}
}
