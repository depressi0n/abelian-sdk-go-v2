package abelian

import (
	"errors"
	"strconv"
	"strings"
)

// ParseAbelToNeutrino converts a nonnegative decimal ABEL amount to integer
// neutrinos. The amount must have digits before the decimal point and, if a
// point is present, one to seven digits after it. The result must fit in int64.
func ParseAbelToNeutrino(amount string) (int64, error) {
	const decimalPlaces = 7
	whole, fraction, hasFraction := strings.Cut(amount, ".")
	if whole == "" || (hasFraction && fraction == "") || len(fraction) > decimalPlaces {
		return 0, errors.New("invalid ABEL amount")
	}

	digits := whole + fraction + strings.Repeat("0", decimalPlaces-len(fraction))
	neutrinos, err := strconv.ParseUint(digits, 10, 63)
	if errors.Is(err, strconv.ErrRange) {
		return 0, errors.New("ABEL amount exceeds int64 neutrino range")
	}
	if err != nil {
		return 0, errors.New("invalid ABEL amount")
	}
	return int64(neutrinos), nil
}
