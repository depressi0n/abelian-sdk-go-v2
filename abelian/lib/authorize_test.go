package main

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/abesuite/abec/abecryptox"
	"github.com/abesuite/abec/chainhash"
	"github.com/abesuite/abec/wire"
	"github.com/pqabelian/abelian-sdk-go-v2/abelian"
	core "github.com/pqabelian/abelian-sdk-go-v2/abelian/crypto"
	pb "github.com/pqabelian/abelian-sdk-go-v2/abelian/lib/proto"
	"google.golang.org/protobuf/proto"
)

// A nil result means the call must return NULL.
func callNative[T any](t *testing.T, call func([]byte) *T, args, result proto.Message) {
	t.Helper()
	input, err := proto.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	p := unsafe.Pointer(call(input))
	if p == nil {
		if result != nil {
			t.Fatalf("%T returned NULL", args)
		}
		return
	}
	defer freeResult(p)
	if result == nil {
		t.Fatalf("%T accepted invalid arguments", args)
	}
	size := *(*int32)(p)
	if err := proto.Unmarshal(unsafe.Slice((*byte)(unsafe.Add(p, 4)), size), result); err != nil {
		t.Fatalf("decode %T: %v", result, err)
	}
}

func transferScriptForTest(t *testing.T, owner *abelian.RootSeedAccount, host []byte, recipient *core.CryptoAddress) ([]byte, []byte) {
	t.Helper()
	const version = abelian.AutScriptVersion
	mint, err := abecryptox.AutCoinbaseTxGen(version, 50, []*abecryptox.AutTxOutputDesc{
		abecryptox.NewAutTxOutDesc(abecryptox.AutTxoTypePublic, 50, nil),
	})
	if err != nil {
		t.Fatal(err)
	}
	script, err := mint.TxOuts[0].Serialize()
	if err != nil {
		t.Fatal(err)
	}
	ok, value, _, pk, sk, err := owner.ReceiveCTAUTToken(version, abelian.CTAUTTypeMint, script, wire.TxVersion, host)
	if err != nil || !ok {
		t.Fatalf("receive test token: %v", err)
	}
	input := abelian.NewInputTokenDesc(version, script, pk, sk, value)
	memo, witness, err := abelian.CreateCTAUTTransferScript(version, abelian.AutId{1},
		0, []*abelian.InputTokenDesc{input}, 0, []*abelian.Recipient{{CryptoAddress: *recipient, Value: value}}, nil)
	if err != nil || len(witness) == 0 {
		t.Fatalf("create transfer script with witness: %v", err)
	}
	return memo, witness
}

func verifyAuthorizedTransfer(t *testing.T, result *pb.AssembleAuthorizedRawTransferTxResult, coins []*wire.TxOutAbe, memo, witness []byte) {
	t.Helper()
	var signed wire.MsgTxAbe
	if err := signed.DeserializeFull(bytes.NewReader(result.Data)); err != nil {
		t.Fatal(err)
	}
	id := signed.TxId()
	if !bytes.Equal(id[:], result.Txid) || !bytes.Equal(signed.AutWitness, witness) ||
		!bytes.Equal(signed.TxMemo, memo) || len(signed.TxIns) != len(coins) {
		t.Fatal("assembled transaction or raw txid does not match the request")
	}
	var inputs []*abecryptox.AbeTxInDetail
	for i, input := range signed.TxIns {
		inputs = append(inputs, abecryptox.NewAbeTxInDetail(input.PreviousOutPointRing.RingId(),
			[]*wire.TxOutAbe{coins[i]}, input.SerialNumber))
	}
	if err := abecryptox.TransferTxVerify(&signed, inputs); err != nil {
		t.Fatal(err)
	}
}

func TestNativeAuthorizeTransfer(t *testing.T) {
	const network = abelian.TestNet
	values := []uint64{1, 1999} // The first coin hosts the AUT token. The second pays the fee.
	roots := make([]*core.CryptoSeeds, len(values))
	var funding []*abecryptox.AbeTxOutputDesc
	var addresses []*abelian.AbelAddress
	for i := range roots {
		seed, err := core.GenerateSeed(core.CryptoSchemePQRingCTX, core.PrivacyLevelPseudonymCT)
		if err != nil {
			t.Fatal(err)
		}
		roots[i] = seed
		keys, err := core.GenerateCryptoKeysAndAddressByRootSeeds(seed)
		if err != nil {
			t.Fatal(err)
		}
		addresses = append(addresses, abelian.NewAbelAddressFromCryptoAddress(network, keys.CryptoAddress))
		funding = append(funding, abecryptox.NewAbeTxOutDesc(keys.CryptoAddress.Data(), values[i]))
	}
	coins, err := abecryptox.CoinbaseTxGen(funding, &wire.MsgTxAbe{Version: wire.TxVersion, TxFee: 2000})
	if err != nil {
		t.Fatal(err)
	}
	request := &pb.GenerateUnsignedRawTxWithRingArgs{
		TxFee: 100,
		TxOutDescs: []*pb.TxOutDescMessage{
			{AbelAddress: addresses[0].Data(), Value: 1},
			{AbelAddress: addresses[1].Data(), Value: 1899},
		},
	}
	txID := bytes.Repeat([]byte{1}, chainhash.HashSize)
	blocks := [][]byte{txID, bytes.Repeat([]byte{2}, chainhash.HashSize), bytes.Repeat([]byte{3}, chainhash.HashSize)}
	for i, output := range coins.TxOuts {
		var buf bytes.Buffer
		if err := wire.WriteTxOutAbe(&buf, 0, wire.TxVersion, output); err != nil {
			t.Fatal(err)
		}
		request.TxInDescs = append(request.TxInDescs, &pb.TxInDescWithRingMessage{
			TxID: txID, Index: int32(i), RingVersion: wire.TxVersion, RingBlockHeight: 480000,
			BlockIDs: blocks, IsCoinbase: true,
			Members: []*pb.RingMemberMessage{{TxID: txID, Index: int32(i), TxOutData: buf.Bytes()}},
		})
	}
	memo, witness := transferScriptForTest(t, signerAccount(network, roots[0]),
		request.TxInDescs[0].Members[0].TxOutData, addresses[0].GetCryptoAddress())
	for _, tc := range []struct {
		name          string
		memo, witness []byte
	}{
		{"ABEL", nil, nil},
		{"CTAUT", memo, witness},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request.TxMemo = tc.memo
			var unsigned pb.GenerateUnsignedRawTxWithRingResult
			callNative(t, GenerateUnsignedRawTxWithRing, request, &unsigned)
			var prepared pb.PrepareAuthorizeTransferTxResult
			callNative(t, PrepareAuthorizeTransferTx, &pb.PrepareAuthorizeTransferTxArgs{
				SerializedTxRequest: unsigned.Data, AutWitness: tc.witness,
			}, &prepared)
			assembly := &pb.AssembleAuthorizedRawTransferTxArgs{
				SerializedRawTxTemplate: prepared.SerializedRawTxTemplate,
				AutWitness:              tc.witness,
			}
			for i, seed := range roots {
				args := &pb.AuthorizeRawTransferTxArgs{
					SerializedTxRequest: unsigned.Data, SerializedRawTxTemplate: prepared.SerializedRawTxTemplate,
					ChainID: int32(network), SignIdx: int32(i),
					SpendKeyRootSeed: seed.CoinSpendKeySeed(), ViewKeyRootSeed: seed.CoinValueKeySeed(),
					DetectorRootKey: seed.CoinDetectorKey(),
				}
				var authorization pb.AuthorizeRawTransferTxResult
				callNative(t, AuthorizeRawTransferTx, args, &authorization)
				assembly.Authorizations = append(assembly.Authorizations, &authorization)
				if i == 0 {
					for _, idx := range []int32{-1, 1, 2, 256} { // wrong owner or invalid index
						args.SignIdx = idx
						callNative(t, AuthorizeRawTransferTx, args, nil)
					}
					args.SignIdx, args.ChainID = 0, 256
					callNative(t, AuthorizeRawTransferTx, args, nil)
					args.ChainID, args.SpendKeyRootSeed = int32(network), nil
					callNative(t, AuthorizeRawTransferTx, args, nil)
				}
			}
			var result pb.AssembleAuthorizedRawTransferTxResult
			callNative(t, AssembleAuthorizedRawTransferTx, assembly, &result)
			verifyAuthorizedTransfer(t, &result, coins.TxOuts, tc.memo, tc.witness)

			assembly.AutWitness = []byte{1}
			callNative(t, AssembleAuthorizedRawTransferTx, assembly, nil)
			if len(tc.witness) > 0 {
				assembly.AutWitness = nil
				callNative(t, AssembleAuthorizedRawTransferTx, assembly, nil)
			}
			assembly.AutWitness = tc.witness
			assembly.Authorizations[0].SerializedSimpleSignatureMLP = nil
			callNative(t, AssembleAuthorizedRawTransferTx, assembly, nil)
		})
	}
}
