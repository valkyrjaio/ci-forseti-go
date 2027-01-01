/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package vector_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/checkout"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/manifest"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/outcome/data"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector"
)

// reportVariable names the report that TestAReportOfAnotherProcess makes.
const reportVariable = "FORSETI_REPORT"

// newSampleReporter creates a reporter for the sample checkout.
func newSampleReporter(t *testing.T, manifestName string) *vector.VectorReporter {
	t.Helper()

	return vector.NewVectorReporter(
		vector.NewVectorLoader(
			checkout.NewCheckout(fixtures.GetHarnessPath(t, "checkouts/valid"), nil),
			manifest.NewManifest(fixtures.GetHarnessPath(t, "manifests/"+manifestName+".json")),
		),
		newSampleRunner(t, nil),
	)
}

func TestEachCaseOfAnOperationPasses(t *testing.T) {
	t.Parallel()

	newSampleReporter(t, "every-key").RunVectors(t, "sample.greeter.greet", func(input any) (any, error) {
		name, err := vector.ReadString(input)

		switch {
		case err != nil || name == "":
			return nil, err
		case name == " ":
			return nil, newSampleError(t, "SampleFirstException", "The name is unknown.")
		case name == "nobody" || name == "refused":
			return nil, newSampleError(t, "SampleFirstException", "")
		default:
			return "Hello, " + name, nil
		}
	})
}

func TestTheReporterGivesItsRunner(t *testing.T) {
	t.Parallel()

	runner := newSampleRunner(t, nil)

	if actual := vector.NewVectorReporter(nil, runner).GetRunner(); actual != runner {
		t.Errorf("expected the runner of the reporter, and got %v", actual)
	}
}

func TestTheReportOfEachOutcome(t *testing.T) {
	t.Parallel()

	const failure = "fatal: a"

	tests := map[data.OutcomeStatus]string{
		data.OutcomeStatusPass:    "",
		data.OutcomeStatusGap:     "skip: a",
		data.OutcomeStatusSkip:    "skip: a",
		data.OutcomeStatusFailure: failure,
		data.OutcomeStatusDefect:  failure,
		"":                        failure,
	}

	for status, expected := range tests {
		t.Run(string(status), func(t *testing.T) {
			t.Parallel()

			recorder := &fixtures.RecordingTestFixture{}

			vector.AssertOutcome(recorder, data.Outcome{Status: status, Message: "a"})

			if recorder.Report != expected {
				t.Errorf("expected %q, and got %q", expected, recorder.Report)
			}
		})
	}
}

func TestACaseReadsItsCopyOfAFixture(t *testing.T) {
	t.Parallel()

	newSampleReporter(t, "every-key").RunVectors(t, "sample.greeter.read", func(input any) (any, error) {
		values, err := vector.ReadMap(input)
		if err != nil {
			return nil, err
		}

		paths, err := vector.ReadList(values["files"])
		if err != nil {
			return nil, err
		}

		path, err := vector.ReadString(paths[0])
		if err != nil {
			return nil, err
		}

		contents, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}

		letter := map[string]string{}
		err = json.Unmarshal(contents, &letter)

		return letter["greeting"], err
	})
}

// TestAReportOfAnotherProcess reports cases that do not pass, so it does nothing
// outside the process that TestTheReportOfEachCase starts.
func TestAReportOfAnotherProcess(t *testing.T) {
	t.Parallel()

	manifestName, operation, isReport := strings.Cut(os.Getenv(reportVariable), " ")
	if !isReport {
		return
	}

	newSampleReporter(t, manifestName).RunVectors(t, operation, func(any) (any, error) {
		return "Hello, Ada", nil
	})
}

func TestTheReportOfEachCase(t *testing.T) {
	t.Parallel()

	const name = "TestAReportOfAnotherProcess"

	tests := map[string]struct {
		report   string
		expected []string
		isPass   bool
	}{
		"a failure": {"every-key sample.greeter.greet", []string{
			"--- PASS: " + name + "/a-name-gives-a-greeting",
			"--- FAIL: " + name + "/a-null-result-is-an-outcome",
			`Expected: null. Actual: "Hello, Ada"`,
			"--- FAIL: " + name + "/an-empty-name-throws-with-a-message",
		}, false},
		"a gap": {"undeclared sample.greeter.greet", []string{
			"--- PASS: " + name + "/a-name-gives-a-greeting",
			"--- SKIP: " + name + "/a-null-result-is-an-outcome",
			"Gap: parity.json does not declare the component `sample`",
		}, true},
		"an unknown operation": {"every-key sample.greeter.absent", []string{"--- FAIL: " + name + " ", "sample.greeter.absent"}, false},
	}

	for title, test := range tests {
		t.Run(title, func(t *testing.T) {
			t.Parallel()

			output, err := runReport(t, name, test.report)

			if isPass := err == nil; isPass != test.isPass {
				t.Errorf("expected a pass to be %t, and got %v", test.isPass, err)
			}

			for _, text := range test.expected {
				if !strings.Contains(output, text) {
					t.Errorf("expected %q in the report:\n%s", text, output)
				}
			}
		})
	}
}

// runReport runs one test of this file in a process of its own.
func runReport(t *testing.T, name string, report string) (string, error) {
	t.Helper()

	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	command := exec.CommandContext(t.Context(), program, "-test.v", "-test.run", "^"+name+"$")
	command.Env = append(os.Environ(), reportVariable+"="+report)

	output, err := command.CombinedOutput()

	return string(output), err
}
