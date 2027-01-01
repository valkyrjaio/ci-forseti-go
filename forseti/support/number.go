/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package support

import (
	"encoding/json"
	"math/big"
)

// numberPrecision is the number of bits that a number is read with. An integer
// needs 64 of them, and the others show a fraction beside a large number.
const numberPrecision = 256

// GetNumber returns the value of a number, and reports whether its exponent is
// one that it can read. A float64 does not hold every integer.
func GetNumber(number json.Number) (*big.Float, bool) {
	value, _, err := big.ParseFloat(number.String(), 10, numberPrecision, big.ToNearestEven)

	return value, err == nil
}
