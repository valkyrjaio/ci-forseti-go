/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package vector

import (
	"errors"
	"strings"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/checkout"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/manifest"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/outcome/data"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/throwable/exception"
)

// continuousIntegrationVariable is not empty where the checks run in CI.
const continuousIntegrationVariable = "CI"

type VectorParity struct {
	checkout    *checkout.Checkout
	manifest    *manifest.Manifest
	environment []string
}

// NewVectorParity creates the checks of a checkout and a manifest. A nil
// environment is the one of the process.
func NewVectorParity(checkout *checkout.Checkout, manifest *manifest.Manifest, environment []string) *VectorParity {
	return &VectorParity{checkout: checkout, manifest: manifest, environment: environment}
}

// PinnedRevision checks that the checkout is at the revision that the manifest
// pins, with no local change.
func (p *VectorParity) PinnedRevision() data.Outcome {
	return getOutcome(p.comparePinnedRevision())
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

// newFailure creates the outcome of a check that does not pass.
func newFailure(message string) data.Outcome {
	return data.Outcome{Status: data.OutcomeStatusFailure, Message: message}
}
