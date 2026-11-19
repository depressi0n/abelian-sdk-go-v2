package abelian

import "testing"

func TestParseAbelToNeutrino(t *testing.T) {
	for input, want := range map[string]int64{
		"0":                    0,
		"0.0000001":            1,
		"0.57":                 5_700_000,
		"1.13":                 11_300_000,
		"2":                    20_000_000,
		"0002.0100":            20_100_000,
		"900719925.4740993":    9_007_199_254_740_993,
		"922337203685.4775807": 9_223_372_036_854_775_807,
	} {
		got, err := ParseAbelToNeutrino(input)
		if err != nil || got != want {
			t.Errorf("ParseAbelToNeutrino(%q) = %d, %v, want %d", input, got, err, want)
		}
	}

	for _, input := range []string{
		"", ".57", "1.", "1.2.3", "-0", "-1.5", "+1", " 1", "1e12",
		"NaN", "Inf", "1_000", "１２", "0.00000001", "922337203685.4775808", "922337203686",
	} {
		if got, err := ParseAbelToNeutrino(input); got != 0 || err == nil {
			t.Errorf("ParseAbelToNeutrino(%q) = %d, %v, want zero and an error", input, got, err)
		}
	}
}
