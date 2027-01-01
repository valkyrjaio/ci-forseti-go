/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package exception_test

import (
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/throwable/contract"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/throwable/exception"
)

func TestEachErrorIsAForsetiThrowable(t *testing.T) {
	t.Parallel()

	throwables := map[string]contract.ForsetiThrowable{
		"":             &exception.ForsetiRuntimeError{},
		"no message":   exception.NewVectorDefectError("no message"),
		"the manifest": exception.NewVectorDefectError("the manifest"),
		"the result":   exception.NewVectorFailureError("the result"),
	}

	for message, throwable := range throwables {
		if throwable.Error() != message {
			t.Errorf("expected the message %q, and got %q", message, throwable.Error())
		}

		if !throwable.IsForsetiThrowable() {
			t.Errorf("expected %T to be a Forseti throwable", throwable)
		}
	}
}

func TestTheInvalidArgumentErrorIsAForsetiThrowable(t *testing.T) {
	t.Parallel()

	var throwable contract.ForsetiThrowable = &exception.ForsetiInvalidArgumentError{}

	if throwable.Error() != "" || !throwable.IsForsetiThrowable() {
		t.Errorf("expected an empty Forseti throwable, and got %q", throwable.Error())
	}
}
