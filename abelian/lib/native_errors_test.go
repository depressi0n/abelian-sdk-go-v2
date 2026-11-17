package main

import (
	"bytes"
	"fmt"
	"testing"

	core "github.com/pqabelian/abelian-sdk-go-v2/abelian/crypto"
	pb "github.com/pqabelian/abelian-sdk-go-v2/abelian/lib/proto"
	"google.golang.org/protobuf/proto"
)

func returnsNull[T any](call func([]byte) *T) func([]byte) bool {
	return func(input []byte) bool { return call(input) == nil }
}

func panickingResult[T any](recoverer func(**T)) (result *T) {
	defer recoverer(&result)
	result = new(T)
	panic("test panic after setting a result")
}

func TestNativePanicDiscardsResult(t *testing.T) {
	if panickingResult(recoverResult) != nil {
		t.Fatal("recovered panic must discard the result")
	}
}

func TestNativeMalformedProtobuf(t *testing.T) {
	exports := map[string]func([]byte) bool{
		"GenerateEntropySeed":                                   returnsNull(GenerateEntropySeed),
		"EntropySeedToMnemonics":                                returnsNull(EntropySeedToMnemonics),
		"MnemonicsToEntropySeed":                                returnsNull(MnemonicsToEntropySeed),
		"EntropySeedToCryptoSeed":                               returnsNull(EntropySeedToCryptoSeed),
		"MnemonicsToCryptoSeed":                                 returnsNull(MnemonicsToCryptoSeed),
		"EntropySeedToPublicRandRootSeed":                       returnsNull(EntropySeedToPublicRandRootSeed),
		"MnemonicsToPublicRandRootSeed":                         returnsNull(MnemonicsToPublicRandRootSeed),
		"GenerateSafeCryptoSeed":                                returnsNull(GenerateSafeCryptoSeed),
		"GenerateCryptoKeysAndAddressByRootSeeds":               returnsNull(GenerateCryptoKeysAndAddressByRootSeeds),
		"SequenceNoToPublicRand":                                returnsNull(SequenceNoToPublicRand),
		"GenerateCryptoKeysAndAddressByRootSeedsFromPublicRand": returnsNull(GenerateCryptoKeysAndAddressByRootSeedsFromPublicRand),
		"GetCoinAddressFromCryptoAddress":                       returnsNull(GetCoinAddressFromCryptoAddress),
		"GetAbelAddressFromCryptoAddress":                       returnsNull(GetAbelAddressFromCryptoAddress),
		"GetCryptoAddressFromAbelAddress":                       returnsNull(GetCryptoAddressFromAbelAddress),
		"GetShortAbelAddressFromAbelAddress":                    returnsNull(GetShortAbelAddressFromAbelAddress),
		"CoinReceiveFromTxOutData":                              returnsNull(CoinReceiveFromTxOutData),
		"GenerateRawTxRequest":                                  returnsNull(GenerateRawTxRequest),
		"GenerateRawTxData":                                     returnsNull(GenerateRawTxData),
		"GenerateCoinSerialNumber":                              returnsNull(GenerateCoinSerialNumber),
		"GetFingerprintFromCoinAddress":                         returnsNull(GetFingerprintFromCoinAddress),
		"DecodeCoinAddressFromSerializedTxOutData":              returnsNull(DecodeCoinAddressFromSerializedTxOutData),
	}
	for name, call := range exports {
		t.Run(name, func(t *testing.T) {
			for _, input := range [][]byte{{0xff}, {0x0a, 0x01}, {0x0d, 0x01}} {
				if !call(input) {
					t.Fatal("malformed protobuf must return NULL")
				}
			}
		})
	}
}

func TestNativeCoreErrors(t *testing.T) {
	for name, call := range map[string]func([]byte) bool{
		"entropy":        returnsNull(EntropySeedToMnemonics),
		"mnemonics":      returnsNull(MnemonicsToEntropySeed),
		"coin-address":   returnsNull(GetFingerprintFromCoinAddress),
		"crypto-address": returnsNull(GetCoinAddressFromCryptoAddress),
		"abel-address":   returnsNull(GetCryptoAddressFromAbelAddress),
		"tx-output":      returnsNull(DecodeCoinAddressFromSerializedTxOutData),
	} {
		t.Run(name, func(t *testing.T) {
			if !call(nil) {
				t.Fatal("invalid fields must return NULL")
			}
		})
	}
}

func TestNativeTxOutputErrors(t *testing.T) {
	args := &pb.GenerateRawTxRequestArgs{TxOutDescs: []*pb.TxOutDescMessage{{AbelAddress: []byte{1}}}}
	if _, err := newTxDescFromArgs(args); err == nil {
		t.Fatal("invalid output address accepted")
	}
	input, err := proto.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	if GenerateRawTxRequest(input) != nil {
		t.Fatal("invalid output address must return NULL")
	}
}

func TestNativeRootSeedCounts(t *testing.T) {
	valid := &pb.GenerateRawTxDataArgs{
		PrivacyLevels:        []int32{int32(core.PrivacyLevelPseudonym)},
		SpendKeyRootSeeds:    [][]byte{make([]byte, 64)},
		SerialNoKeyRootSeeds: [][]byte{nil},
		ViewKeyRootSeeds:     [][]byte{nil},
		DetectorRootKeys:     [][]byte{make([]byte, 64)},
	}
	root, err := core.NewRootSeeds(core.CryptoSchemePQRingCTX, core.PrivacyLevelPseudonym,
		valid.SpendKeyRootSeeds[0], nil, nil, valid.DetectorRootKeys[0])
	if err != nil {
		t.Fatal(err)
	}
	want, err := root.Serialize()
	if err != nil {
		t.Fatal(err)
	}
	input, err := proto.Marshal(valid)
	if err != nil {
		t.Fatal(err)
	}
	var decoded pb.GenerateRawTxDataArgs
	if err := proto.Unmarshal(input, &decoded); err != nil {
		t.Fatal(err)
	}
	got, err := newSignerCryptoSeeds(&decoded)
	if err != nil || len(got) != 1 || !bytes.Equal(got[0], want) {
		t.Fatalf("pseudonym seed slots changed: %v", err)
	}
	for _, name := range []string{"spend", "serial", "view", "detector"} {
		for _, count := range []int{0, 2} {
			t.Run(fmt.Sprintf("%s/%d", name, count), func(t *testing.T) {
				args := proto.Clone(valid).(*pb.GenerateRawTxDataArgs)
				seeds := make([][]byte, count)
				switch name {
				case "spend":
					args.SpendKeyRootSeeds = seeds
				case "serial":
					args.SerialNoKeyRootSeeds = seeds
				case "view":
					args.ViewKeyRootSeeds = seeds
				case "detector":
					args.DetectorRootKeys = seeds
				}
				if _, err := newSignerCryptoSeeds(args); err == nil {
					t.Fatal("mismatched seed counts accepted")
				}
				input, err := proto.Marshal(args)
				if err != nil {
					t.Fatal(err)
				}
				if GenerateRawTxData(input) != nil {
					t.Fatal("mismatched seed counts must return NULL")
				}
			})
		}
	}
}
