/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package support_test

import (
	"encoding/json"
	"math/big"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
)

func TestGetNumberKeepsEachDigitOfAnInteger(t *testing.T) {
	t.Parallel()

	tests := map[json.Number]uint64{
		"7.0":                    7,
		"1e3":                    1000,
		"9007199254740993":       9007199254740993,
		"18446744073709551615.0": 18446744073709551615,
	}

	for number, expected := range tests {
		value, isRead := support.GetNumber(number)
		if !isRead {
			t.Fatalf("expected the value of %s", number)
		}

		if actual, accuracy := value.Uint64(); actual != expected || accuracy != big.Exact {
			t.Errorf("expected %d, and got %s", expected, value)
		}
	}
}

func TestGetNumberTellsAFractionBesideALargeNumber(t *testing.T) {
	t.Parallel()

	// 64 bits round this number to an integer.
	value, isRead := support.GetNumber("18446744073709551615.5")
	if !isRead || value.IsInt() {
		t.Errorf("expected a fraction, and got %v", value)
	}
}

func TestGetNumberReportsAnExponentThatItCannotRead(t *testing.T) {
	t.Parallel()

	value, isRead := support.GetNumber("1e9999999999")
	if isRead {
		t.Errorf("expected no value, and got %v", value)
	}
}
