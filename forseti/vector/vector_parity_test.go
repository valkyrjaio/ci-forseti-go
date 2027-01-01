/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package vector_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/checkout"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/manifest"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/outcome/data"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector"
)

func TestPinnedRevisionVectors(t *testing.T) {
	t.Parallel()

	fixtures.RunHarnessVectors(t, "pinned-revision", func(t *testing.T, harnessCase fixtures.HarnessVectorFixture) {
		t.Helper()

		state, _ := harnessCase.Input["state"].(string)
		created, pin := buildState(t, state)
		environment := []string{"CI="}

		if harnessCase.Input["continuousIntegration"] == true {
			environment = []string{"CI=true"}
		}

		assertHarnessOutcome(
			t,
			harnessCase,
			vector.NewVectorParity(created, writePin(t, pin), environment).PinnedRevision(),
		)
	})
}

func TestParityVectors(t *testing.T) {
	t.Parallel()

	fixtures.RunHarnessVectors(t, "parity", func(t *testing.T, harnessCase fixtures.HarnessVectorFixture) {
		t.Helper()

		checkoutName, _ := harnessCase.Input["checkout"].(string)
		manifestName, _ := harnessCase.Input["manifest"].(string)
		parity := vector.NewVectorParity(
			checkout.NewCheckout(fixtures.GetHarnessPath(t, filepath.Join("checkouts", checkoutName)), nil),
			manifest.NewManifest(fixtures.GetHarnessPath(t, filepath.Join("manifests", manifestName+".json"))),
			nil,
		)

		switch harnessCase.Input["check"] {
		case "known-components":
			assertHarnessOutcome(t, harnessCase, parity.KnownComponents())
		case "known-adapters":
			assertHarnessOutcome(t, harnessCase, parity.KnownAdapters())
		case "consumers":
			component, _ := harnessCase.Input["component"].(string)
			assertHarnessOutcome(t, harnessCase, parity.Consumers(component, getConsumed(t, harnessCase)))
		default:
			t.Fatalf("unknown check %v", harnessCase.Input["check"])
		}
	})
}

// getConsumed returns the operations that a case consumes.
func getConsumed(t *testing.T, harnessCase fixtures.HarnessVectorFixture) []string {
	t.Helper()

	consumed, isList := support.GetStrings(harnessCase.Input["consumed"])
	if !isList {
		t.Fatalf("expected a list of operations, and got %v", harnessCase.Input["consumed"])
	}

	return consumed
}

// assertHarnessOutcome checks an outcome against the expected one of a case.
func assertHarnessOutcome(t *testing.T, harnessCase fixtures.HarnessVectorFixture, outcome data.Outcome) {
	t.Helper()

	if harnessCase.Expect["status"] != string(outcome.Status) {
		t.Fatalf("expected the status %v, and got %s: %s", harnessCase.Expect["status"], outcome.Status, outcome.Message)
	}

	texts, _ := harnessCase.Expect["messageContains"].([]any)

	if isPass := outcome.Status == data.OutcomeStatusPass; isPass != (outcome.Message == "") {
		t.Errorf("expected a message only for an outcome that is no pass, and got %s: %q", outcome.Status, outcome.Message)
	}

	for _, text := range texts {
		expected, _ := text.(string)
		if expected == "" || !strings.Contains(outcome.Message, expected) {
			t.Errorf("expected the message to hold %q, and it is %q", expected, outcome.Message)
		}
	}
}

// writePin writes a manifest that pins a revision.
func writePin(t *testing.T, pin string) *manifest.Manifest {
	t.Helper()

	return manifest.NewManifest(fixtures.WriteFileFixture(
		t,
		t.TempDir(),
		"parity.json",
		`{"vectors": "`+pin+`", "components": []}`,
	))
}

// buildState builds the repository of a state, and returns its checkout and the
// revision to pin.
func buildState(t *testing.T, state string) (*checkout.Checkout, string) {
	t.Helper()

	const greeting = "component/sample/vectors/greeter.greet.json"

	// Each of these states changes one file after the commit.
	changes := map[string][2]string{
		"changed-vector":    {greeting, "{}"},
		"new-vector":        {"component/sample/vectors/greeter.leave.json", "{}"},
		"new-directory":     {"component/added/vectors/greeter.greet.json", "{}"},
		"changed-elsewhere": {"NOTES.md", "Notes"},
		"broken-index":      {".git/index", "broken"},
	}

	if state == "inside-another-repository" {
		repository := fixtures.NewGitRepositoryFixture(t, "copy")
		repository.Initialize()

		return checkout.NewCheckout(filepath.Join(repository.GetRoot(), "copy"), repository.GetEnvironment()),
			repository.Commit()
	}

	repository := fixtures.NewGitRepositoryFixture(t, ".")
	path := repository.GetRoot()
	environment := repository.GetEnvironment()

	if state == "plain-copy" {
		return checkout.NewCheckout(path, environment), strings.Repeat("a", 40)
	}

	repository.Initialize()

	if state == "no-commit" {
		return checkout.NewCheckout(path, environment), strings.Repeat("a", 40)
	}

	pin := repository.Commit()

	change, isChange := changes[state]

	switch {
	case isChange:
		fixtures.WriteFileFixture(t, path, change[0], change[1])
	case state == "at-the-pin":
	case state == "at-another-revision":
		repository.Commit()
	case state == "git-variable-names-another-repository":
		environment = append(environment, "GIT_DIR="+createOtherRepository(t))
	case state == "through-a-symbolic-link":
		path = createLink(t, repository)
	default:
		t.Fatalf("unknown state %q", state)
	}

	return checkout.NewCheckout(path, environment), pin
}

// createLink creates a symbolic link to the root of a repository, and returns its
// path.
func createLink(t *testing.T, repository *fixtures.GitRepositoryFixture) string {
	t.Helper()

	link := filepath.Join(repository.GetDirectory(), "link")

	err := os.Symlink(repository.GetRoot(), link)
	if err != nil {
		t.Fatal(err)
	}

	return link
}

// createOtherRepository creates a repository at another revision, and returns
// the path of its git directory.
func createOtherRepository(t *testing.T) string {
	t.Helper()

	repository := fixtures.NewGitRepositoryFixture(t, "other")
	repository.Initialize()
	repository.Commit()

	return filepath.Join(repository.GetRoot(), ".git")
}

func TestPinnedRevisionReportsABrokenManifestAsADefect(t *testing.T) {
	t.Parallel()

	outcome := vector.NewVectorParity(
		checkout.NewCheckout("/absent", nil),
		manifest.NewManifest("/absent/parity.json"),
		nil,
	).PinnedRevision()

	expected := data.Outcome{
		Status:  data.OutcomeStatusDefect,
		Message: "Cannot read `/absent/parity.json`: no such file or directory",
	}
	if outcome != expected {
		t.Errorf("expected %v, and got %v", expected, outcome)
	}
}

func TestEachCheckReportsADefect(t *testing.T) {
	t.Parallel()

	path := fixtures.GetHarnessPath(t, "checkouts/valid")
	declared := manifest.NewManifest(fixtures.GetHarnessPath(t, "manifests/declared.json"))
	noManifest := vector.NewVectorParity(checkout.NewCheckout(path, nil), manifest.NewManifest("/absent.json"), nil)
	noCheckout := vector.NewVectorParity(checkout.NewCheckout("/absent", nil), declared, nil)

	const (
		manifestMessage = "Cannot read `/absent.json`: no such file or directory"
		checkoutMessage = "Cannot read `/absent/component`: it is not a readable directory"
		vectorsMessage  = "Cannot read `/absent/component/sample/vectors`: it is not a readable directory"
	)

	tests := map[string]struct {
		outcome data.Outcome
		message string
	}{
		"the components and the manifest": {noManifest.KnownComponents(), manifestMessage},
		"the adapters and the manifest":   {noManifest.KnownAdapters(), manifestMessage},
		"the consumers and the manifest":  {noManifest.Consumers("sample", nil), manifestMessage},
		"the components and the checkout": {noCheckout.KnownComponents(), checkoutMessage},
		"the adapters and the checkout":   {noCheckout.KnownAdapters(), checkoutMessage},
		"the consumers and the checkout":  {noCheckout.Consumers("sample", nil), vectorsMessage},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if expected := (data.Outcome{Status: data.OutcomeStatusDefect, Message: test.message}); test.outcome != expected {
				t.Errorf("expected %v, and got %v", expected, test.outcome)
			}
		})
	}
}

func TestAGapWithEveryConsumerNamesOnlyTheComponent(t *testing.T) {
	t.Parallel()

	outcome := vector.NewVectorParity(
		checkout.NewCheckout(fixtures.GetHarnessPath(t, "checkouts/valid"), nil),
		manifest.NewManifest(fixtures.GetHarnessPath(t, "manifests/undeclared.json")),
		nil,
	).Consumers("other", []string{"other.counter.count"})

	expected := data.Outcome{
		Status:  data.OutcomeStatusGap,
		Message: "Gap: parity.json does not declare the component `other`.",
	}
	if outcome != expected {
		t.Errorf("expected %v, and got %v", expected, outcome)
	}
}

// newParity creates the checks of the valid checkout.
func newParity(t *testing.T) *vector.VectorParity {
	t.Helper()

	return vector.NewVectorParity(
		checkout.NewCheckout(fixtures.GetHarnessPath(t, "checkouts/valid"), nil),
		manifest.NewManifest(fixtures.GetHarnessPath(t, "manifests/declared.json")),
		nil,
	)
}

func TestConsumedOperationsAreInOrderAndAppearOnce(t *testing.T) {
	t.Parallel()

	const first = `package a_test

func TestA(t *testing.T) {
	fixtures.RunVectors(t, "mail.send-all", nil)
	fixtures.RunVectors(t, "mail.log", nil)
}
`

	const second = `package fixtures

func Load() { loader.GetCases("mail.send", ""); loader.GetCases("mail.log", "") }
`

	directory := t.TempDir()
	fixtures.WriteFileFixture(t, directory, "a_test.go", first)
	fixtures.WriteFileFixture(t, directory, "mail/fixtures/mail_fixture.go", second)

	actual, err := newParity(t).GetConsumedOperations(directory)
	if err != nil {
		t.Fatal(err)
	}

	if expected := []string{"mail.log", "mail.send", "mail.send-all"}; !slices.Equal(expected, actual) {
		t.Errorf("expected %q, and got %q", expected, actual)
	}
}

func TestConsumedOperationsReportWhatCannotBeRead(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()
	absent := filepath.Join(directory, "absent")

	_, err := newParity(t).GetConsumedOperations(absent)

	fixtures.AssertErrorFixture(t, err, "Cannot read `"+absent+"`: it is not a readable directory")

	link := filepath.Join(directory, "a_test.go")

	// No user can read a link to a file that does not exist.
	err = os.Symlink(absent, link)
	if err != nil {
		t.Fatal(err)
	}

	_, err = newParity(t).GetConsumedOperations(directory)

	fixtures.AssertErrorFixture(t, err, "Cannot read `"+link+"`: no such file or directory")
}
