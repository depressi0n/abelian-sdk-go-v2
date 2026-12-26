package abelian

import (
	"strings"
	"testing"

	"github.com/abesuite/abec/abeutil"
	"github.com/pqabelian/abelian-sdk-go-v2/abelian/crypto"
)

func TestUnsignedTransactionAmountValidation(t *testing.T) {
	const maxAmount = int64(abeutil.MaxNeutrino)
	address := NewAbelAddressFromCryptoAddress(MainNet, testCryptoAddress(t, crypto.CryptoSchemePQRingCT, crypto.PrivacyLevelFullPrivacyPre))
	builders := map[string]func([]*TxOutDesc, int64) (*UnsignedRawTx, error){
		"blocks": func(outputs []*TxOutDesc, fee int64) (*UnsignedRawTx, error) {
			return GenerateUnsignedRawTx(&TxDesc{TxFee: fee, TxOutDescs: outputs})
		},
		"rings": func(outputs []*TxOutDesc, fee int64) (*UnsignedRawTx, error) {
			return GenerateUnsignedRawTxWithRing(&TxDescWithRing{TxFee: fee, TxOutDescs: outputs})
		},
	}
	for name, build := range builders {
		t.Run(name+"/invalid address", func(t *testing.T) {
			outputs := []*TxOutDesc{{AbelAddress: &AbelAddress{}, CoinValue: 1}}
			if tx, err := build(outputs, 0); tx != nil || err == nil || !strings.Contains(err.Error(), "transaction output 0 address") {
				t.Fatalf("expected an invalid output address error, got %v", err)
			}
		})
		for _, tc := range []struct {
			name string
			fee  int64
			out  int64
			want string
		}{
			{"negative fee", -1, 0, "transaction fee"},
			{"oversized fee", maxAmount + 1, 0, "transaction fee"},
			{"negative output", 0, -1, "transaction output 0 amount"},
			{"oversized output", 0, maxAmount + 1, "transaction output 0 amount"},
			{"zero", 0, 0, "outPointsToSpend is empty"},
			{"maximum fee", maxAmount, 0, "outPointsToSpend is empty"},
			{"maximum output", 0, maxAmount, "outPointsToSpend is empty"},
		} {
			t.Run(name+"/"+tc.name, func(t *testing.T) {
				outputs := []*TxOutDesc{{AbelAddress: address, CoinValue: tc.out}}
				if tx, err := build(outputs, tc.fee); tx != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("build() = %v, %v, want error containing %q", tx, err, tc.want)
				}
			})
		}
	}
}

func TestRootSeedSigningRejectsCountMismatch(t *testing.T) {
	signer := NewRootSeedAccount(MainNet, AccountPrivacyLevelPseudonym, nil, nil, nil, nil)
	request := &UnsignedRawTx{Data: []byte{2}}
	for name, sign := range map[string]func(*UnsignedRawTx, []Account) (*SignedRawTx, error){
		"transfer": GenerateSignedRawTx,
		"ctaut":    GenerateSignedRawTxForCTAUT,
	} {
		t.Run(name, func(t *testing.T) {
			tx, err := sign(request, []Account{signer})
			if tx != nil || err == nil || !strings.Contains(err.Error(), "root seed count") {
				t.Fatalf("expected a root seed count error, got %v", err)
			}
		})
	}
	if tx, id, err := crypto.GenerateTransferTransactionByRootSeeds(request.Data, nil); tx != nil || id != nil ||
		err == nil || !strings.Contains(err.Error(), "root seed count") {
		t.Fatalf("expected a root seed count error from serialized signer, got %v", err)
	}
}
