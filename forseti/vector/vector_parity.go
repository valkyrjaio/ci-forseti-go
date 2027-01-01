/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package vector

import (
	"cmp"
	"errors"
	"slices"
	"strings"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/checkout"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/manifest"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/outcome/data"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/throwable/exception"
)

// continuousIntegrationVariable is not empty where the checks run in CI.
const continuousIntegrationVariable = "CI"

// operationPositions holds the position of the operation in a call of the loader
// and of the reporter, by the name of the function.
var operationPositions = map[string]int{"GetCases": 0, "RunVectors": 1}

type VectorParity struct {
	checkout    *checkout.Checkout
	manifest    *manifest.Manifest
	loader      *VectorLoader
	environment []string
}

// NewVectorParity creates the checks of a checkout and a manifest. A nil
// environment is the one of the process.
func NewVectorParity(checkout *checkout.Checkout, manifest *manifest.Manifest, environment []string) *VectorParity {
	return &VectorParity{
		checkout:    checkout,
		manifest:    manifest,
		loader:      NewVectorLoader(checkout, manifest),
		environment: environment,
	}
}

// PinnedRevision checks that the checkout is at the revision that the manifest
// pins, with no local change.
func (p *VectorParity) PinnedRevision() data.Outcome {
	return getOutcome(p.comparePinnedRevision())
}

// KnownComponents checks that Forseti has vectors for each component that the
// manifest declares.
func (p *VectorParity) KnownComponents() data.Outcome {
	declared, manifestErr := p.manifest.GetDeclaredComponents()
	known, checkoutErr := p.loader.GetKnownComponents()

	return getOutcome(
		getMissingOutcome("No vectors exist for the components: ", getMissing(declared, known)),
		cmp.Or(manifestErr, checkoutErr),
	)
}

// KnownAdapters checks that a vector file names each adapter that the manifest
// declares.
func (p *VectorParity) KnownAdapters() data.Outcome {
	unknown, err := p.loader.GetUnknownAdapters()

	return getOutcome(getMissingOutcome("No vectors exist for the adapters: ", unknown), err)
}

// Consumers checks that the tests consume each operation of a component. It
// takes the operations that the tests consume.
func (p *VectorParity) Consumers(component string, consumed []string) data.Outcome {
	declared, manifestErr := p.manifest.GetDeclaredComponents()
	operations, checkoutErr := p.loader.GetOperations(component)
	outcome := getMissingOutcome("No test consumes: ", getMissing(operations, consumed))

	if !slices.Contains(declared, component) {
		message := "Gap: parity.json does not declare the component `" + component + "`. " + outcome.Message
		outcome = data.Outcome{Status: data.OutcomeStatusGap, Message: strings.TrimSuffix(message, " ")}
	}

	return getOutcome(outcome, cmp.Or(manifestErr, checkoutErr))
}

// GetConsumedOperations returns the operations that the test files of a directory
// take from the loader or the reporter, in order.
func (p *VectorParity) GetConsumedOperations(directory string) ([]string, error) {
	files, err := support.GetTestFiles(directory)
	if err != nil {
		return nil, err
	}

	operations := []string{}

	for _, file := range files {
		arguments, err := support.GetLiteralArguments(file, operationPositions)
		if err != nil {
			return nil, err
		}

		operations = append(operations, arguments...)
	}

	slices.Sort(operations)

	return slices.Compact(operations), nil
}

// comparePinnedRevision returns the outcome of the check.
func (p *VectorParity) comparePinnedRevision() (data.Outcome, error) {
	pinned, err := p.manifest.GetPinnedRevision()
	if err != nil {
		return data.Outcome{}, err
	}

	revision, err := p.checkout.GetRevision()
	if err != nil {
		return data.Outcome{}, err
	}

	if revision == "" {
		return p.getUnknownRevisionOutcome(), nil
	}

	if revision != pinned {
		return newFailure("The Forseti checkout is at " + revision + ", and parity.json pins " + pinned), nil
	}

	changes, err := p.checkout.GetChanges()
	if err != nil {
		return data.Outcome{}, err
	}

	if len(changes) > 0 {
		return newFailure("The Forseti checkout has local changes: " + strings.Join(changes, ", ")), nil
	}

	return data.Outcome{Status: data.OutcomeStatusPass, Message: ""}, nil
}

// getUnknownRevisionOutcome returns the outcome for a checkout with no revision.
// CI clones the pinned revision, so a skip there would hide a pin that nothing
// checked.
func (p *VectorParity) getUnknownRevisionOutcome() data.Outcome {
	status := data.OutcomeStatusSkip

	if support.GetVariable(p.environment, continuousIntegrationVariable) != "" {
		status = data.OutcomeStatusFailure
	}

	return data.Outcome{
		Status:  status,
		Message: "The Forseti checkout is not a git checkout of its own, so its revision is unknown",
	}
}

// getOutcome returns the outcome of a check, and the outcome of its error where
// the check returned one.
func getOutcome(outcome data.Outcome, err error) data.Outcome {
	if err == nil {
		return outcome
	}

	if _, isFailure := errors.AsType[*exception.VectorFailureError](err); isFailure {
		return newFailure(err.Error())
	}

	return data.Outcome{Status: data.OutcomeStatusDefect, Message: err.Error()}
}

// getMissing returns each name that another list does not hold, in order.
func getMissing(names []string, others []string) []string {
	missing := []string{}

	for _, name := range names {
		if !slices.Contains(others, name) {
			missing = append(missing, name)
		}
	}

	slices.Sort(missing)

	return missing
}

// getMissingOutcome returns a failure that lists the missing names, and a pass
// where no name is missing.
func getMissingOutcome(message string, missing []string) data.Outcome {
	if len(missing) == 0 {
		return data.Outcome{Status: data.OutcomeStatusPass, Message: ""}
	}

	return newFailure(message + strings.Join(missing, ", "))
}

// newFailure creates the outcome of a check that does not pass.
func newFailure(message string) data.Outcome {
	return data.Outcome{Status: data.OutcomeStatusFailure, Message: message}
}
