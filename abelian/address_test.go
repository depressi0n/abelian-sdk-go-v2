package abelian

import (
	"bytes"
	"crypto/sha256"
	"testing"

	"github.com/pqabelian/abelian-sdk-go-v2/abelian/crypto"
)

func testCryptoAddress(t *testing.T, scheme crypto.CryptoScheme, privacy crypto.PrivacyLevel) *crypto.CryptoAddress {
	t.Helper()
	seed, err := crypto.GenerateSeed(scheme, privacy)
	if err != nil {
		t.Fatal(err)
	}
	seedBytes, err := seed.Serialize()
	if err != nil {
		t.Fatal(err)
	}
	keys, err := crypto.GenerateCryptoKeysAndAddressBySeedBytes(seedBytes)
	if err != nil {
		t.Fatal(err)
	}
	return keys.CryptoAddress
}

func TestAbelAddressValidation(t *testing.T) {
	for _, tc := range []struct {
		name    string
		scheme  crypto.CryptoScheme
		privacy crypto.PrivacyLevel
		network NetworkID
	}{
		{"legacy", crypto.CryptoSchemePQRingCT, crypto.PrivacyLevelFullPrivacyPre, MainNet},
		{"full privacy", crypto.CryptoSchemePQRingCTX, crypto.PrivacyLevelFullPrivacyRand, RegressionNet},
		{"pseudonym", crypto.CryptoSchemePQRingCTX, crypto.PrivacyLevelPseudonym, TestNet},
		{"pseudonym CT", crypto.CryptoSchemePQRingCTX, crypto.PrivacyLevelPseudonymCT, SimNet},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cryptoAddress := testCryptoAddress(t, tc.scheme, tc.privacy)
			if err := cryptoAddress.GetCoinAddress().Validate(); err != nil {
				t.Fatalf("generated coin address is invalid: %v", err)
			}
			address := NewAbelAddressFromCryptoAddress(tc.network, cryptoAddress)
			parsed, err := NewAbelAddress(bytes.Clone(address.Data()))
			if err != nil || parsed.GetNetID() != tc.network || !bytes.Equal(parsed.Data(), address.Data()) {
				t.Fatalf("generated Abel address failed to parse: %v", err)
			}
			short, err := GetShortAbelAddressFromAbelAddress(parsed)
			if err != nil {
				t.Fatal(err)
			}
			if err := short.Validate(); err != nil {
				t.Fatal(err)
			}
			parsed.Data()[len(parsed.Data())-1] ^= 1
			if !bytes.Equal(parsed.GetChecksum(), parsed.Data()[len(parsed.Data())-sha256.Size:]) {
				t.Fatal("GetChecksum did not return the stored checksum")
			}
			if err := parsed.Validate(); err == nil {
				t.Fatal("changed checksum accepted by Validate")
			}
			if _, err := GetShortAbelAddressFromAbelAddress(parsed); err == nil {
				t.Fatal("derived a short address from an invalid checksum")
			}
			if _, err := NewAbelAddress(parsed.Data()); err == nil {
				t.Fatal("changed checksum accepted by NewAbelAddress")
			}
			other := NewAbelAddressFromCryptoAddress(tc.network, testCryptoAddress(t, tc.scheme, tc.privacy))
			copy(other.Data()[len(other.Data())-sha256.Size:], address.GetChecksum())
			if err := other.Validate(); err == nil {
				t.Fatal("different recipient accepted with the original checksum")
			}
			if _, err := NewAbelAddress(other.Data()); err == nil {
				t.Fatal("parsed a different recipient with the original checksum")
			}
			unknownNetwork := NewAbelAddressFromCryptoAddress(SimNet+1, cryptoAddress)
			if err := unknownNetwork.Validate(); err == nil {
				t.Fatal("unknown network accepted by Validate")
			}
			if _, err := NewAbelAddress(unknownNetwork.Data()); err == nil {
				t.Fatal("unknown network accepted")
			}
		})
	}
}

func TestShortAbelAddressFieldBounds(t *testing.T) {
	fingerprint := make([]byte, sha256.Size+1)
	hash := make([]byte, sha256.Size-1)
	metadata := &MetaData{Version: 1, NetID: SimNet, CryptoScheme: crypto.CryptoSchemePQRingCTX, PrivacyLevel: crypto.PrivacyLevelPseudonymCT}
	if _, err := NewShortAbelAddress(SimNet, fingerprint, hash); err == nil {
		t.Error("legacy short address accepted incorrectly sized fields")
	}
	if _, err := NewShortAbelAddressV2(metadata, fingerprint, hash); err == nil {
		t.Error("v2 short address accepted incorrectly sized fields")
	}
	for _, metadata := range []MetaData{{CryptoScheme: 4}, {PrivacyLevel: 4}} {
		if _, err := metadata.Bytes(); err == nil {
			t.Error("short address metadata accepted a value outside two bits")
		}
	}
	legacy, err := NewShortAbelAddress(15, make([]byte, sha256.Size), make([]byte, sha256.Size))
	if err != nil {
		t.Fatal(err)
	}
	if err := legacy.Validate(); err != nil {
		t.Fatalf("legacy chain ID at the upper bound is invalid: %v", err)
	}
}
