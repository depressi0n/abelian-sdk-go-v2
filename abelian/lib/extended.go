package main

import "C"

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/abesuite/abec/abecryptox/abecryptoxparam"
	"github.com/abesuite/abec/chainhash"
	"github.com/abesuite/abec/wire"
	"github.com/pqabelian/abelian-sdk-go-v2/abelian"
	core "github.com/pqabelian/abelian-sdk-go-v2/abelian/crypto"
	pb "github.com/pqabelian/abelian-sdk-go-v2/abelian/lib/proto"
	"google.golang.org/protobuf/proto"
)

//export ExtractPublicRandFromCoinAddress
func ExtractPublicRandFromCoinAddress(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	var args pb.ExtractPublicRandFromCoinAddressArgs
	if err := proto.Unmarshal(argsData, &args); err != nil {
		return nil
	}
	publicRand, err := abecryptoxparam.PQRingCTXPP.ExtractPublicRandFromCoinAddress(args.CoinAddress)
	if err != nil {
		return nil
	}
	return marshalResultAndPackToRetData(&pb.ExtractPublicRandFromCoinAddressResult{PublicRand: publicRand})
}

func signerAccount(network abelian.NetworkID, seeds *core.CryptoSeeds) *abelian.RootSeedAccount {
	return abelian.NewRootSeedAccount(network, abelian.AccountPrivacyLevel(seeds.PrivacyLevel()),
		seeds.CoinSpendKeySeed(), seeds.CoinSerialNumberKeySeed(), seeds.CoinValueKeySeed(), seeds.CoinDetectorKey())
}

//export MessageSignatureSign
func MessageSignatureSign(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	var args pb.MessageSignatureSignArgs
	if err := proto.Unmarshal(argsData, &args); err != nil {
		return nil
	}
	address, err := abelian.NewAbelAddress(args.AbelAddress)
	if err != nil {
		return nil
	}
	cryptoAddress := address.GetCryptoAddress()
	seeds, err := core.NewRootSeeds(cryptoAddress.GetCryptoScheme(), cryptoAddress.GetPrivacyLevel(),
		args.SpendKeyRootSeed, args.SerialNoKeyRootSeed, args.ViewKeyRootSeed, args.DetectorRootKey)
	if err != nil {
		return nil
	}
	signature, err := abelian.MessageSignatureSign(signerAccount(address.GetNetID(), seeds), args.AbelAddress, args.Message)
	if err != nil {
		return nil
	}
	return marshalResultAndPackToRetData(&pb.MessageSignatureSignResult{Signature: signature})
}

//export MessageSignatureVerify
func MessageSignatureVerify(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	var args pb.MessageSignatureVerifyArgs
	if err := proto.Unmarshal(argsData, &args); err != nil {
		return nil
	}
	if len(args.AbelAddress) == 0 || len(args.Message) == 0 || len(args.Signature) == 0 {
		return nil
	}
	err := abelian.MessageSignatureVerify(args.AbelAddress, args.Message, args.Signature)
	return marshalResultAndPackToRetData(&pb.MessageSignatureVerifyResult{Valid: err == nil})
}

func ringInput(input *pb.TxInDescWithRingMessage) (*abelian.TxInDescWithRing, error) {
	if input == nil || len(input.TxID) != chainhash.HashSize || input.RingBlockHeight < 0 {
		return nil, errors.New("invalid ring input")
	}
	index, err := checkedTxOutIndex(input.Index)
	if err != nil {
		return nil, err
	}
	blockCount, err := wire.GetBlockNumPerRingGroupByRingVersion(input.RingVersion)
	if err != nil || len(input.BlockIDs) != int(blockCount) {
		return nil, errors.New("invalid ring version or block count")
	}
	maxMembers, err := wire.GetTxoRingSizeByRingVersion(input.RingVersion)
	if err != nil || len(input.Members) == 0 || len(input.Members) > int(maxMembers) {
		return nil, errors.New("invalid ring size")
	}
	blocks := make([]string, len(input.BlockIDs))
	for i, id := range input.BlockIDs {
		if len(id) != chainhash.HashSize {
			return nil, fmt.Errorf("invalid block ID at index %d", i)
		}
		blocks[i] = hex.EncodeToString(id)
	}
	coins := make([]*abelian.CoinID, len(input.Members))
	outputs := make([][]byte, len(input.Members))
	for i, member := range input.Members {
		if member == nil || len(member.TxID) != chainhash.HashSize {
			return nil, fmt.Errorf("invalid coin ID at index %d", i)
		}
		memberIndex, err := checkedTxOutIndex(member.Index)
		if err != nil {
			return nil, err
		}
		reader := bytes.NewReader(member.TxOutData)
		var output wire.TxOutAbe
		if err := wire.ReadTxOutAbe(reader, 0, input.RingVersion, &output); err != nil {
			return nil, fmt.Errorf("ring member %d: %w", i, err)
		}
		if reader.Len() != 0 || output.Version != input.RingVersion || len(output.TxoScript) == 0 {
			return nil, fmt.Errorf("invalid output at ring index %d", i)
		}
		coins[i] = abelian.NewCoinID(hex.EncodeToString(member.TxID), memberIndex)
		outputs[i] = member.TxOutData
	}
	ring, err := abelian.NewCoinRing(input.RingVersion, int64(input.RingBlockHeight), blocks, coins, outputs, input.IsCoinbase)
	if err != nil {
		return nil, err
	}
	return &abelian.TxInDescWithRing{TxID: hex.EncodeToString(input.TxID), TxOutIndex: index, TxoRing: ring}, nil
}

//export GenerateUnsignedRawTxWithRing
func GenerateUnsignedRawTxWithRing(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	var args pb.GenerateUnsignedRawTxWithRingArgs
	if err := proto.Unmarshal(argsData, &args); err != nil {
		return nil
	}
	if len(args.TxMemo) > int(abecryptoxparam.MaxAllowedTxMemoSize) {
		return nil
	}
	inputs := make([]*abelian.TxInDescWithRing, len(args.TxInDescs))
	for i, input := range args.TxInDescs {
		desc, err := ringInput(input)
		if err != nil {
			return nil
		}
		inputs[i] = desc
	}
	outputs, err := newTxOutDescs(args.TxOutDescs)
	if err != nil {
		return nil
	}
	tx, err := abelian.GenerateUnsignedRawTxWithRing(abelian.NewTxDescWithRingWithMemo(inputs, outputs, args.TxFee, args.TxMemo))
	if err != nil {
		return nil
	}
	return marshalResultAndPackToRetData(&pb.GenerateUnsignedRawTxWithRingResult{Data: tx.Data})
}

//export GenerateSignedRawTxForCTAUT
func GenerateSignedRawTxForCTAUT(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	var args pb.GenerateSignedRawTxForCTAUTArgs
	if err := proto.Unmarshal(argsData, &args); err != nil {
		return nil
	}
	if args.Transaction == nil || args.ChainID < 0 || args.ChainID > int32(abelian.SimNet) ||
		len(args.AutWitness) > int(abecryptoxparam.MaxAllowedAutWitnessSize) {
		return nil
	}
	roots, err := newSignerRoots(args.Transaction)
	if err != nil {
		return nil
	}
	signers := make([]abelian.Account, len(roots))
	for i, root := range roots {
		signers[i] = signerAccount(abelian.NetworkID(args.ChainID), root)
	}
	unsigned := &abelian.UnsignedRawTx{Data: args.Transaction.SerializedTxRequest, AutWitness: args.AutWitness}
	signed, err := abelian.GenerateSignedRawTxForCTAUT(unsigned, signers)
	if err != nil || !validTransferWitness(signed.Data, args.AutWitness, true) {
		return nil
	}
	txid, err := chainhash.NewHashFromStr(signed.TxID)
	if err != nil {
		return nil
	}
	return marshalResultAndPackToRetData(&pb.GenerateSignedRawTxForCTAUTResult{Data: signed.Data, Txid: txid[:]})
}

// The SDK attaches the witness verbatim. The script parser checks its hash when present.
func validTransferWitness(data, witness []byte, requireCTAUT bool) bool {
	script, err := abelian.ExtractAutScriptFromHostTx(data)
	if err != nil {
		return false
	}
	if script == nil {
		return !requireCTAUT && len(witness) == 0
	}
	registration := script.Type() == abelian.CTAUTTypeRegistration || script.Type() == abelian.CTAUTTypeReRegistration
	return registration == (len(witness) == 0)
}
