package crypto

import (
	"bytes"
	"errors"
	"testing"
)

func TestRootSeedSigningRejectsRandSeeds(t *testing.T) {
	seeds, err := GenerateSeed(CryptoSchemePQRingCT, PrivacyLevelFullPrivacyPre)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := seeds.Serialize()
	if err != nil {
		t.Fatal(err)
	}
	if data, id, err := GenerateTransferTransactionByRootSeeds([]byte{1}, [][]byte{encoded}); data != nil ||
		id != nil || !errors.Is(err, ErrMismatchedSeedType) {
		t.Fatalf("expected a root seed type error, got %v", err)
	}
}

func TestCryptoSeedsRejectInvalidLengths(t *testing.T) {
	const scheme, privacy = CryptoSchemePQRingCT, PrivacyLevelFullPrivacyPre
	size, err := GetCryptoSchemeParamSeedBytesLen(scheme)
	if err != nil {
		t.Fatal(err)
	}
	valid := make([]byte, size)
	for _, tc := range []struct {
		name         string
		spend, value []byte
	}{
		{"missing spend", nil, valid},
		{"empty fields", []byte{}, []byte{}},
		{"short value", valid, make([]byte, size-1)},
		{"long spend", make([]byte, size+1), valid},
		{"incorrect lengths with correct total", make([]byte, size-1), make([]byte, size+1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if seeds, err := NewRandSeeds(scheme, privacy, tc.spend, nil, tc.value, nil, nil); seeds != nil || !errors.Is(err, ErrCorruptedSeed) {
				t.Fatalf("NewRandSeeds error = %v, want ErrCorruptedSeed", err)
			}
			seeds := &CryptoSeeds{
				seedsType: seedsTypeRand, cryptoScheme: scheme, privacyLevel: privacy,
				coinSpendKeySeed: tc.spend, coinValueKeySeed: tc.value,
			}
			if data, err := seeds.Serialize(); data != nil || !errors.Is(err, ErrCorruptedSeed) {
				t.Fatalf("Serialize error = %v, want ErrCorruptedSeed", err)
			}
			if keys, err := GenerateCryptoKeysAndAddressByRandSeeds(seeds); keys != nil || !errors.Is(err, ErrCorruptedSeed) {
				t.Fatalf("direct derivation error = %v, want ErrCorruptedSeed", err)
			}
		})
	}
}

func TestCryptoSeedsRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name    string
		scheme  CryptoScheme
		privacy PrivacyLevel
	}{
		{"legacy", CryptoSchemePQRingCT, PrivacyLevelFullPrivacyPre},
		{"full privacy", CryptoSchemePQRingCTX, PrivacyLevelFullPrivacyRand},
		{"pseudonym", CryptoSchemePQRingCTX, PrivacyLevelPseudonym},
		{"pseudonym CT", CryptoSchemePQRingCTX, PrivacyLevelPseudonymCT},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkRoundTrip := func(seeds *CryptoSeeds) []byte {
				t.Helper()
				encoded, err := seeds.Serialize()
				if err != nil {
					t.Fatal(err)
				}
				parsed, err := NewCryptoSeedFromBytes(encoded)
				if err != nil {
					t.Fatal(err)
				}
				reencoded, err := parsed.Serialize()
				if err != nil || parsed.seedsType != seeds.seedsType || !bytes.Equal(encoded, reencoded) {
					t.Fatalf("seed round trip failed: %v", err)
				}
				return encoded
			}

			seeds, err := GenerateSeed(tc.scheme, tc.privacy)
			if err != nil {
				t.Fatal(err)
			}
			encoded := checkRoundTrip(seeds)
			keys, err := GenerateCryptoKeysAndAddressBySeedBytes(encoded)
			if err != nil {
				t.Fatal(err)
			}
			if tc.scheme == CryptoSchemePQRingCT {
				return
			}

			if tc.privacy == PrivacyLevelPseudonymCT {
				invalid := *seeds
				invalid.coinValueKeySeed = nil
				if _, err := NewRootSeeds(tc.scheme, tc.privacy, invalid.CoinSpendKeySeed(), nil,
					invalid.CoinValueKeySeed(), invalid.CoinDetectorKey()); !errors.Is(err, ErrCorruptedSeed) {
					t.Fatalf("missing pseudonym CT value seed error = %v, want ErrCorruptedSeed", err)
				}
				if _, err := GenerateCryptoKeysAndAddressByRootSeeds(&invalid); !errors.Is(err, ErrCorruptedSeed) {
					t.Fatalf("direct root derivation error = %v, want ErrCorruptedSeed", err)
				}
			}

			publicRand, err := ExtractPublicRandFromCryptoAddress(keys.CryptoAddress)
			if err != nil {
				t.Fatal(err)
			}
			randSeeds, err := GenerateRandSeedsByRootSeedsFromPublicRand(encoded, publicRand)
			if err != nil {
				t.Fatal(err)
			}
			regenerated, err := GenerateCryptoKeysAndAddressBySeedBytes(checkRoundTrip(randSeeds))
			if err != nil || !bytes.Equal(keys.CryptoAddress.Data(), regenerated.CryptoAddress.Data()) {
				t.Fatalf("derived address changed: %v", err)
			}
			randSeeds.publicRand = publicRand[:len(publicRand)-1]
			if _, err := randSeeds.Serialize(); !errors.Is(err, ErrCorruptedSeed) {
				t.Fatalf("short public randomness error = %v, want ErrCorruptedSeed", err)
			}
		})
	}
}
