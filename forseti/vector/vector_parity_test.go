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
	"strings"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/checkout"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/manifest"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/outcome/data"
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

// assertHarnessOutcome checks an outcome against the expected one of a case.
func assertHarnessOutcome(t *testing.T, harnessCase fixtures.HarnessVectorFixture, outcome data.Outcome) {
	t.Helper()

	if harnessCase.Expect["status"] != string(outcome.Status) {
		t.Fatalf("expected the status %v, and got %s: %s", harnessCase.Expect["status"], outcome.Status, outcome.Message)
	}

	texts, _ := harnessCase.Expect["messageContains"].([]any)
	if len(texts) == 0 && outcome.Message != "" {
		t.Errorf("expected no message, and got %q", outcome.Message)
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
