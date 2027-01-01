/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package checkout_test

import (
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

func TestTheCheckoutKeepsItsEnvironment(t *testing.T) {
	t.Parallel()

	environment := []string{checkout.PathVariable + "=" + fixtures.GetHarnessPath(t, "checkouts/valid")}

	created, err := checkout.NewCheckoutFromEnvironment(environment)
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(environment, created.GetEnvironment()) {
		t.Errorf("expected the environment %v, and got %v", environment, created.GetEnvironment())
	}

	if actual := checkout.NewCheckout("/forseti", nil).GetEnvironment(); actual != nil {
		t.Errorf("expected no environment, and got %v", actual)
	}
}

func TestTheLastEntryOfAVariableApplies(t *testing.T) {
	t.Parallel()

	path := fixtures.GetHarnessPath(t, "checkouts/valid")

	created, err := checkout.NewCheckoutFromEnvironment([]string{
		checkout.PathVariable + "=/absent",
		checkout.PathVariable + "=" + path,
		checkout.PathVariable + "_OTHER=/other",
	})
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
