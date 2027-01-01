/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package checkout_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/checkout"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/fixtures"
)

func TestFromEnvironmentVectors(t *testing.T) {
	t.Parallel()

	fixtures.RunHarnessVectors(t, "from-environment", func(t *testing.T, vector fixtures.HarnessVectorFixture) {
		t.Helper()

		environment := []string{}
		path, isSet := vector.Input["path"].(string)

		if path != "" {
			path = fixtures.GetHarnessPath(t, path)
		}

		if isSet {
			environment = append(environment, checkout.PathVariable+"="+path)
		}

		created, err := checkout.NewCheckoutFromEnvironment(environment)
		if err != nil {
			fixtures.AssertHarnessDefect(t, vector, err)

			return
		}

		if vector.Expect["status"] != "pass" {
			t.Fatalf("expected the status %v, and the checkout loaded", vector.Expect["status"])
		}

		if created.GetPath() != path {
			t.Errorf("expected the path %q, and got %q", path, created.GetPath())
		}
	})
}

func TestTheDefaultIsTheEnvironmentOfTheProcess(t *testing.T) {
	path := fixtures.GetHarnessPath(t, "checkouts/valid")

	t.Setenv(checkout.PathVariable, path)

	created, err := checkout.NewCheckoutFromEnvironment(nil)
	if err != nil {
		t.Fatal(err)
	}

	if created.GetPath() != path {
		t.Errorf("expected the path %q, and got %q", path, created.GetPath())
	}
}

func TestAComponentFileIsNoCheckout(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()
	fixtures.WriteFileFixture(t, directory, "component", "")

	_, err := checkout.NewCheckoutFromEnvironment([]string{checkout.PathVariable + "=" + directory})

	fixtures.AssertErrorFixture(
		t,
		err,
		"Set VALKYRJA_VECTORS_PATH to the absolute path of a checkout of Forseti at the pinned revision",
	)
}

func TestTheEnvironmentReachesGit(t *testing.T) {
	t.Parallel()

	repository := fixtures.NewGitRepositoryFixture(t, ".")
	repository.Initialize()

	revision := repository.Commit()

	created, err := checkout.NewCheckoutFromEnvironment(
		append(repository.GetEnvironment(), checkout.PathVariable+"="+repository.GetRoot()),
	)
	if err != nil {
		t.Fatal(err)
	}

	assertRevision(t, created, revision)

	// Git reads its configuration from the home directory, and a broken one stops it.
	fixtures.WriteFileFixture(t, repository.GetDirectory(), ".gitconfig", "[")

	assertRevision(t, created, "")
}

func TestANilEnvironmentGivesGitTheOneOfTheProcess(t *testing.T) {
	repository := fixtures.NewGitRepositoryFixture(t, ".")
	repository.Initialize()
	repository.Commit()

	// A broken configuration stops git, and only HOME leads git to it.
	home := t.TempDir()
	fixtures.WriteFileFixture(t, home, ".gitconfig", "[")
	t.Setenv("HOME", home)

	assertRevision(t, checkout.NewCheckout(repository.GetRoot(), nil), "")
}

func TestGitGetsNoVariableOfTheCallerThatNamesARepository(t *testing.T) {
	t.Parallel()

	repository := fixtures.NewGitRepositoryFixture(t, ".")
	repository.Initialize()
	repository.Commit()

	environment := append(
		[]string{"GIT_INDEX_FILE=" + filepath.Join(repository.GetDirectory(), "absent")},
		repository.GetEnvironment()...,
	)
	original := slices.Clone(environment)

	assertChanges(t, checkout.NewCheckout(repository.GetRoot(), environment), []string{})

	if !slices.Equal(original, environment) {
		t.Errorf("expected the environment of the caller to stay %q, and got %q", original, environment)
	}
}

// assertRevision checks the revision of a checkout.
func assertRevision(t *testing.T, created *checkout.Checkout, expected string) {
	t.Helper()

	actual, err := created.GetRevision()
	if err != nil {
		t.Fatal(err)
	}

	if actual != expected {
		t.Errorf("expected the revision %q, and got %q", expected, actual)
	}
}

func TestChangesAreInOrderAndHoldTheWholePath(t *testing.T) {
	t.Parallel()

	repository := fixtures.NewGitRepositoryFixture(t, ".")
	repository.Initialize()
	repository.Commit()

	created := checkout.NewCheckout(repository.GetRoot(), repository.GetEnvironment())
	assertChanges(t, created, []string{})

	component := filepath.Join(repository.GetRoot(), "component")

	err := os.Remove(filepath.Join(component, "sample/vectors/greeter.greet.json"))
	if err != nil {
		t.Fatal(err)
	}

	err = os.Rename(filepath.Join(component, "sample/vectors/greeter.read.json"), filepath.Join(component, "é b.json"))
	if err != nil {
		t.Fatal(err)
	}

	repository.Stage()
	fixtures.WriteFileFixture(t, repository.GetRoot(), "a\nb.md", "")
	fixtures.WriteFileFixture(t, repository.GetRoot(), "B.md", "")

	assertChanges(t, created, []string{
		"B.md",
		"a\nb.md",
		"component/sample/vectors/greeter.greet.json",
		"component/sample/vectors/greeter.read.json",
		"component/é b.json",
	})
}

// assertChanges checks the local changes of a checkout.
func assertChanges(t *testing.T, created *checkout.Checkout, expected []string) {
	t.Helper()

	actual, err := created.GetChanges()
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(expected, actual) {
		t.Errorf("expected the changes %q, and got %q", expected, actual)
	}
}

func TestADirectoryOfAnotherRepositoryHasNoRevision(t *testing.T) {
	t.Parallel()

	repository := fixtures.NewGitRepositoryFixture(t, "copy")
	repository.Initialize()
	repository.Commit()

	assertRevision(t, checkout.NewCheckout(filepath.Join(repository.GetRoot(), "copy"), repository.GetEnvironment()), "")
}

func TestARepositoryWithNoCommitIsAFailure(t *testing.T) {
	t.Parallel()

	repository := fixtures.NewGitRepositoryFixture(t, ".")
	repository.Initialize()

	_, err := checkout.NewCheckout(repository.GetRoot(), repository.GetEnvironment()).GetRevision()

	fixtures.AssertErrorFixture(t, err, "Git cannot read the revision of the Forseti checkout")
}

func TestChangesThatGitCannotReadAreAFailure(t *testing.T) {
	t.Parallel()

	_, err := checkout.NewCheckout(filepath.Join(t.TempDir(), "absent"), nil).GetChanges()

	fixtures.AssertErrorFixture(t, err, "Git cannot read the changes of the Forseti checkout")
}

func TestAGitThatDoesNotStartIsAFailure(t *testing.T) {
	path := fixtures.GetHarnessPath(t, "checkouts/valid")

	t.Setenv("PATH", "/nonexistent")

	_, err := checkout.NewCheckout(path, nil).GetRevision()

	fixtures.AssertErrorFixture(t, err, "Git cannot read the revision of the Forseti checkout")
}
