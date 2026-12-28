package main

/*
#include <memory.h>
#include <stdlib.h>
*/
import "C"

import (
	"encoding/hex"
	"fmt"
	"math"

	"github.com/pqabelian/abelian-sdk-go-v2/abelian"
	core "github.com/pqabelian/abelian-sdk-go-v2/abelian/crypto"
	pb "github.com/pqabelian/abelian-sdk-go-v2/abelian/lib/proto"

	"errors"
	"unsafe"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func checkedPrivacyLevel(value int64) (core.PrivacyLevel, error) {
	switch value {
	case int64(core.PrivacyLevelFullPrivacyPre), int64(core.PrivacyLevelFullPrivacyRand),
		int64(core.PrivacyLevelPseudonym), int64(core.PrivacyLevelPseudonymCT):
		return core.PrivacyLevel(value), nil
	default:
		return 0, fmt.Errorf("invalid privacy level %d", value)
	}
}

func checkedTxOutIndex(index int32) (uint8, error) {
	if index < 0 || index > math.MaxUint8 {
		return 0, fmt.Errorf("invalid transaction output index %d", index)
	}
	return uint8(index), nil
}

func packToOutData(data []byte, outData []byte) error {
	size := len(data)
	if size > len(outData) {
		return errors.New("outData is too small")
	}

	C.memcpy(unsafe.Pointer(&outData[0]), unsafe.Pointer(&size), 4)
	if size > 0 {
		C.memcpy(unsafe.Pointer(&outData[4]), unsafe.Pointer(&data[0]), C.size_t(size))
	}

	return nil
}

func packToRetData(data []byte) *C.char {
	size := int32(len(data))
	retData := C.malloc(C.size_t(size) + 4)

	C.memcpy(retData, unsafe.Pointer(&size), 4)
	if size > 0 {
		C.memcpy(unsafe.Pointer(uintptr(retData)+4), unsafe.Pointer(&data[0]), C.size_t(size))
	}

	return (*C.char)(retData)
}

// Go callers of the native exports own the result just like C callers do.
func freeResult(data unsafe.Pointer) {
	C.free(data)
}

// recoverResult contains unexpected Go panics within the C call. Expected errors
// return NULL explicitly; no partially computed result may escape on failure.
func recoverResult(result **C.char) {
	if recover() != nil {
		*result = nil
	}
}

func marshalResultAndPackToRetData(result protoreflect.ProtoMessage) *C.char {
	resultData, err := proto.Marshal(result)
	if err != nil {
		return nil
	}
	return packToRetData(resultData)
}

//export GenerateEntropySeed
func GenerateEntropySeed(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.GenerateEntropySeedArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Do real work.
	entropySeed, err := abelian.GenerateEntropySeed()
	if err != nil {
		return nil
	}

	// Marshal result and return it.
	result := &pb.GenerateEntropySeedResult{
		EntropySeed: entropySeed,
	}
	return marshalResultAndPackToRetData(result)
}

//export EntropySeedToMnemonics
func EntropySeedToMnemonics(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.EntropySeedToMnemonicsArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Do real work.
	mnemonics, err := abelian.EntropySeedToMnemonics(args.GetEntropySeed())
	if err != nil {
		return nil
	}

	// Marshal result and return it.
	result := &pb.EntropySeedToMnemonicsResult{
		Mnemonic: mnemonics,
	}
	return marshalResultAndPackToRetData(result)
}

//export MnemonicsToEntropySeed
func MnemonicsToEntropySeed(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.MnemonicsToEntropySeedArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Do real work.
	entropySeed, err := abelian.MnemonicsToEntropySeed(args.GetMnemonic())
	if err != nil {
		return nil
	}

	// Marshal result and return it.
	result := &pb.MnemonicsToEntropySeedResult{
		EntropySeed: entropySeed,
	}
	return marshalResultAndPackToRetData(result)
}

//export EntropySeedToCryptoSeed
func EntropySeedToCryptoSeed(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.EntropySeedToCryptoSeedArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Do real work.
	SpendKeyRootSeed, SerialNoKeyRootSeed, DetectorRootKey, ViewKeyRootSeed, err := abelian.EntropySeedToCryptoSeed(args.GetEntropySeed())
	if err != nil {
		return nil
	}

	// Marshal result and return it.
	result := &pb.EntropySeedToCryptoSeedResult{
		SpendKeyRootSeed:    SpendKeyRootSeed,
		SerialNoKeyRootSeed: SerialNoKeyRootSeed,
		ViewKeyRootSeed:     ViewKeyRootSeed,
		DetectorRootKey:     DetectorRootKey,
	}
	return marshalResultAndPackToRetData(result)
}

//export MnemonicsToCryptoSeed
func MnemonicsToCryptoSeed(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.MnemonicsToCryptoSeedArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Do real work.
	SpendKeyRootSeed, SerialNoKeyRootSeed, DetectorRootKey, ViewKeyRootSeed, err := abelian.MnemonicsToCryptoSeed(args.GetMnemonic())
	if err != nil {
		return nil
	}

	// Marshal result and return it.
	result := &pb.MnemonicsToCryptoSeedResult{
		SpendKeyRootSeed:    SpendKeyRootSeed,
		SerialNoKeyRootSeed: SerialNoKeyRootSeed,
		ViewKeyRootSeed:     ViewKeyRootSeed,
		DetectorRootKey:     DetectorRootKey,
	}
	return marshalResultAndPackToRetData(result)
}

//export EntropySeedToPublicRandRootSeed
func EntropySeedToPublicRandRootSeed(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.EntropySeedToPublicRandRootSeedArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Do real work.
	accountPublicRandRootSeeds, err := abelian.EntropySeedToPublicRandRootSeed(args.GetEntropySeed())
	if err != nil {
		return nil
	}

	// Marshal result and return it.
	result := &pb.EntropySeedToPublicRandRootSeedResult{
		PublicRandRootSeed: accountPublicRandRootSeeds,
	}
	return marshalResultAndPackToRetData(result)
}

//export MnemonicsToPublicRandRootSeed
func MnemonicsToPublicRandRootSeed(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.MnemonicsToPublicRandRootSeedArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Do real work.
	accountPublicRandRootSeeds, err := abelian.MnemonicsToPublicRandRootSeed(args.GetMnemonic())
	if err != nil {
		return nil
	}

	// Marshal result and return it.
	result := &pb.MnemonicsToPublicRandRootSeedResult{
		PublicRandRootSeed: accountPublicRandRootSeeds,
	}
	return marshalResultAndPackToRetData(result)
}

//export GenerateSafeCryptoSeed
func GenerateSafeCryptoSeed(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.GenerateSafeCryptoSeedArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Do real work.
	privacyLevel, err := checkedPrivacyLevel(int64(args.GetPrivacyLevel()))
	if err != nil {
		return nil
	}
	cryptoSeed, err := core.GenerateSeed(core.CryptoSchemePQRingCTX, privacyLevel)
	if err != nil {
		return nil
	}

	// Marshal result and return it.
	result := &pb.GenerateSafeCryptoSeedResult{
		SpendKeyRootSeed:    cryptoSeed.CoinSpendKeySeed(),
		SerialNoKeyRootSeed: cryptoSeed.CoinSerialNumberKeySeed(),
		ViewKeyRootSeed:     cryptoSeed.CoinValueKeySeed(),
		DetectorRootKey:     cryptoSeed.CoinDetectorKey(),
	}
	return marshalResultAndPackToRetData(result)
}

//export GenerateCryptoKeysAndAddressByRootSeeds
func GenerateCryptoKeysAndAddressByRootSeeds(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.GenerateCryptoKeysAndAddressByRootSeedsArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Prepare data.
	privacyLevel, err := checkedPrivacyLevel(int64(args.GetPrivacyLevel()))
	if err != nil {
		return nil
	}
	cryptoSeed, err := core.NewRootSeeds(
		core.CryptoSchemePQRingCTX,
		privacyLevel,
		args.GetSpendKeyRootSeed(),
		args.GetSerialNoKeyRootSeed(),
		args.GetViewKeyRootSeed(),
		args.GetDetectorRootKey(),
	)
	if err != nil {
		return nil
	}

	// Do real work.
	ckaa, err := core.GenerateCryptoKeysAndAddressByRootSeeds(cryptoSeed)
	if err != nil {
		return nil
	}

	// Marshal result and return it.
	result := &pb.GenerateCryptoKeysAndAddressByRootSeedsResult{
		SpendSecretKey:    ckaa.SpendSecretKey,
		SerialNoSecretKey: ckaa.SerialNoSecretKey,
		ViewSecretKey:     ckaa.ViewSecretKey,
		DetectorKey:       ckaa.DetectorKey,
		CryptoAddress:     ckaa.CryptoAddress.Data(),
	}
	return marshalResultAndPackToRetData(result)
}

//export SequenceNoToPublicRand
func SequenceNoToPublicRand(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.SequenceNoToPublicRandArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Do real work.
	publicRand, err := abelian.SequenceNoToPublicRand(args.GetPublicRandRootSeed(), args.GetSequenceNo())
	if err != nil {
		return nil
	}

	// Marshal result and return it.
	result := &pb.SequenceNoToPublicRandResult{
		PublicRand: publicRand,
	}
	return marshalResultAndPackToRetData(result)
}

//export GenerateCryptoKeysAndAddressByRootSeedsFromPublicRand
func GenerateCryptoKeysAndAddressByRootSeedsFromPublicRand(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.GenerateCryptoKeysAndAddressByRootSeedsFromPublicRandArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Prepare data.
	privacyLevel, err := checkedPrivacyLevel(int64(args.GetPrivacyLevel()))
	if err != nil {
		return nil
	}
	cryptoSeed, err := core.NewRootSeeds(
		core.CryptoSchemePQRingCTX,
		privacyLevel,
		args.GetSpendKeyRootSeed(),
		args.GetSerialNoKeyRootSeed(),
		args.GetViewKeyRootSeed(),
		args.GetDetectorRootKey(),
	)
	if err != nil {
		return nil
	}
	// Serialize root seeds
	serializedRootSeeds, err := cryptoSeed.Serialize()
	if err != nil {
		return nil
	}

	// Do real work.
	ckaa, err := core.GenerateCryptoKeysAndAddressByRootSeedsFromPublicRand(serializedRootSeeds, args.GetPublicRand())
	if err != nil {
		return nil
	}

	// Marshal result and return it.
	result := &pb.GenerateCryptoKeysAndAddressByRootSeedsFromPublicRandResult{
		SpendSecretKey:    ckaa.SpendSecretKey,
		SerialNoSecretKey: ckaa.SerialNoSecretKey,
		ViewSecretKey:     ckaa.ViewSecretKey,
		DetectorKey:       ckaa.DetectorKey,
		CryptoAddress:     ckaa.CryptoAddress.Data(),
	}
	return marshalResultAndPackToRetData(result)
}

//export GetCoinAddressFromCryptoAddress
func GetCoinAddressFromCryptoAddress(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.GetCoinAddressFromCryptoAddressArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Prepare data.
	cryptoAddress, err := core.NewCryptoAddress(args.GetCryptoAddress())
	if err != nil {
		return nil
	}

	// Do real work.
	coinAddress := cryptoAddress.GetCoinAddress()

	// Marshal result and return it.
	result := &pb.GetCoinAddressFromCryptoAddressResult{
		CoinAddress: coinAddress.Data(),
	}
	return marshalResultAndPackToRetData(result)
}

//export GetAbelAddressFromCryptoAddress
func GetAbelAddressFromCryptoAddress(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.GetAbelAddressFromCryptoAddressArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Prepare data.
	cryptoAddress, err := core.NewCryptoAddress(args.GetCryptoAddress())
	if err != nil {
		return nil
	}
	chainID := args.GetChainID()
	if chainID < int32(abelian.MainNet) || chainID > int32(abelian.SimNet) {
		return nil
	}

	// Do real work.
	abelAddress := abelian.NewAbelAddressFromCryptoAddress(abelian.NetworkID(chainID), cryptoAddress)

	// Marshal result and return it.
	result := &pb.GetAbelAddressFromCryptoAddressResult{
		AbelAddress: abelAddress.Data(),
	}
	return marshalResultAndPackToRetData(result)
}

//export GetCryptoAddressFromAbelAddress
func GetCryptoAddressFromAbelAddress(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.GetCryptoAddressFromAbelAddressArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Prepare data.
	abelAddress, err := abelian.NewAbelAddress(args.GetAbelAddress())
	if err != nil {
		return nil
	}

	// Do real work.
	cryptoAddress := abelAddress.GetCryptoAddress()

	// Marshal result and return it.
	result := &pb.GetCryptoAddressFromAbelAddressResult{
		CryptoAddress: cryptoAddress.Data(),
	}
	return marshalResultAndPackToRetData(result)
}

//export GetShortAbelAddressFromAbelAddress
func GetShortAbelAddressFromAbelAddress(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.GetShortAbelAddressFromAbelAddressArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Prepare data.
	abelAddress, err := abelian.NewAbelAddress(args.GetAbelAddress())
	if err != nil {
		return nil
	}

	// Do real work.
	shortAbelAddress, err := abelian.GetShortAbelAddressFromAbelAddress(abelAddress)
	if err != nil {
		return nil
	}

	// Marshal result and return it.
	result := &pb.GetShortAbelAddressFromAbelAddressResult{
		ShortAbelAddress: shortAbelAddress.Data(),
	}
	return marshalResultAndPackToRetData(result)
}

//export CoinReceiveFromTxOutData
func CoinReceiveFromTxOutData(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.CoinReceiveFromTxOutDataArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Prepare data.
	txVersion := args.GetTxVersion()
	serializedTxOut := args.GetTxOutData()
	accountPrivacyLevel, err := checkedPrivacyLevel(int64(args.GetAccountPrivacyLevel()))
	if err != nil {
		return nil
	}
	coinDetectorRootKey := args.GetCoinDetectorRootKey()
	coinViewSecretRootSeed := args.GetCoinViewSecretRootSeed()

	result := &pb.CoinReceiveFromTxOutDataResult{
		Success:   false,
		CoinValue: 0,
	}

	// Do real work.
	privacyLevel, err := core.GetTxoPrivacyLevel(txVersion, serializedTxOut)
	if err != nil {
		return nil
	}
	if accountPrivacyLevel == privacyLevel {
		success, err := core.TxoCoinDetectByCoinDetectorRootKey(txVersion, serializedTxOut, coinDetectorRootKey)
		if err != nil {
			return nil
		}
		if success {
			success, coinValue, err := core.TxoCoinReceiveByRootSeeds(txVersion, serializedTxOut, coinViewSecretRootSeed, coinDetectorRootKey)
			if err != nil {
				return nil
			}
			// Marshal result and return it.
			result.Success = success
			result.CoinValue = coinValue
		}
	}

	return marshalResultAndPackToRetData(result)
}

//export GenerateRawTxRequest
func GenerateRawTxRequest(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.GenerateRawTxRequestArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Prepare data.
	txDesc, err := newTxDescFromArgs(args)
	if err != nil {
		return nil
	}

	// Do real work.
	unsignedRawTx, err := abelian.GenerateUnsignedRawTx(txDesc)
	if err != nil {
		return nil
	}

	// Marshal result and return it.
	result := &pb.GenerateRawTxRequestResult{
		Data: unsignedRawTx.Data,
	}
	return marshalResultAndPackToRetData(result)
}

func newTxDescFromArgs(args *pb.GenerateRawTxRequestArgs) (*abelian.TxDesc, error) {
	// Create txInDescs.
	txInDescMessages := args.GetTxInDescs()
	txInDescs := make([]*abelian.TxInDesc, 0, len(txInDescMessages))
	for _, txInDescMessage := range txInDescMessages {
		txInDesc, err := newTxInDescFromMessage(txInDescMessage)
		if err != nil {
			return nil, err
		}
		txInDescs = append(txInDescs, txInDesc)
	}

	txOutDescs, err := newTxOutDescs(args.GetTxOutDescs())
	if err != nil {
		return nil, err
	}

	// Create txRingBlockDescs.
	txRingBlockDescMessages := args.GetTxRingBlockDescs()
	txRingBlockDescs := make(map[int64]*abelian.TxBlockDesc)
	for _, txRingBlockDescMessage := range txRingBlockDescMessages {
		txRingBlockDesc := newTxRingBlockDescFromMessage(txRingBlockDescMessage)
		txRingBlockDescs[txRingBlockDesc.Height] = txRingBlockDesc
	}

	// Create txFee.
	txFee := args.GetTxFee()

	// Create and return txDesc.
	return abelian.NewTxDesc(txInDescs, txOutDescs, txFee, txRingBlockDescs), nil
}

func newTxInDescFromMessage(txInDescMessage *pb.TxInDescMessage) (*abelian.TxInDesc, error) {
	index, err := checkedTxOutIndex(txInDescMessage.GetIndex())
	if err != nil {
		return nil, err
	}
	return &abelian.TxInDesc{
		BlockHeight:      txInDescMessage.GetHeight(),
		BlockID:          hex.EncodeToString(txInDescMessage.GetBlockID()),
		TxVersion:        txInDescMessage.GetTxVersion(),
		TxID:             hex.EncodeToString(txInDescMessage.GetTxID()),
		TxOutIndex:       index,
		TxOutData:        txInDescMessage.GetTxOutData(),
		CoinValue:        txInDescMessage.GetValue(),
		CoinSerialNumber: txInDescMessage.GetCoinSerialNumber(),
	}, nil
}

func newTxOutDescs(messages []*pb.TxOutDescMessage) ([]*abelian.TxOutDesc, error) {
	outputs := make([]*abelian.TxOutDesc, len(messages))
	for i, message := range messages {
		address, err := abelian.NewAbelAddress(message.GetAbelAddress())
		if err != nil {
			return nil, fmt.Errorf("output %d: %w", i, err)
		}
		outputs[i] = &abelian.TxOutDesc{AbelAddress: address, CoinValue: message.GetValue()}
	}
	return outputs, nil
}

func newTxRingBlockDescFromMessage(txRingBlockDescMessage *pb.BlockDescMessage) *abelian.TxBlockDesc {
	return &abelian.TxBlockDesc{
		BinData: txRingBlockDescMessage.GetBinData(),
		Height:  txRingBlockDescMessage.GetHeight(),
	}
}

//export GenerateRawTxData
func GenerateRawTxData(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.GenerateRawTxDataArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Prepare data.
	serializedTxRequest := args.GetSerializedTxRequest()
	signerCryptoSeeds, err := newSignerCryptoSeeds(args)
	if err != nil {
		return nil
	}

	// Do real work.
	serializedTx, txID, err := core.GenerateTransferTransactionByRootSeeds(serializedTxRequest, signerCryptoSeeds)
	if err != nil {
		return nil
	}

	// Marshal result and return it.
	result := &pb.GenerateRawTxDataResult{
		Data: serializedTx,
		Txid: txID,
	}
	return marshalResultAndPackToRetData(result)
}

func newSignerCryptoSeeds(args *pb.GenerateRawTxDataArgs) ([][]byte, error) {
	roots, err := newSignerRoots(args)
	if err != nil {
		return nil, err
	}
	serialized := make([][]byte, len(roots))
	for i, root := range roots {
		serialized[i], err = root.Serialize()
		if err != nil {
			return nil, err
		}
	}
	return serialized, nil
}

func newSignerRoots(args *pb.GenerateRawTxDataArgs) ([]*core.CryptoSeeds, error) {
	privacyLevels := args.GetPrivacyLevels()
	spendKeyRootSeeds := args.GetSpendKeyRootSeeds()
	serialNoKeyRootSeeds := args.GetSerialNoKeyRootSeeds()
	viewKeyRootSeeds := args.GetViewKeyRootSeeds()
	detectorRootKeys := args.GetDetectorRootKeys()
	numCryptoSeeds := len(privacyLevels)
	if len(spendKeyRootSeeds) != numCryptoSeeds ||
		len(serialNoKeyRootSeeds) != numCryptoSeeds ||
		len(viewKeyRootSeeds) != numCryptoSeeds ||
		len(detectorRootKeys) != numCryptoSeeds {
		return nil, errors.New("mismatched root seed counts")
	}

	roots := make([]*core.CryptoSeeds, numCryptoSeeds)
	for i := range privacyLevels {
		privacyLevel, err := checkedPrivacyLevel(int64(privacyLevels[i]))
		if err != nil {
			return nil, err
		}
		roots[i], err = core.NewRootSeeds(core.CryptoSchemePQRingCTX, privacyLevel,
			spendKeyRootSeeds[i],
			serialNoKeyRootSeeds[i],
			viewKeyRootSeeds[i],
			detectorRootKeys[i])
		if err != nil {
			return nil, err
		}
	}
	return roots, nil
}

//export GenerateCoinSerialNumber
func GenerateCoinSerialNumber(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.GenerateCoinSerialNumberArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Prepare data.
	index, err := checkedTxOutIndex(args.GetIndex())
	if err != nil {
		return nil
	}
	outpoint, err := core.NewOutPointFromTxId(hex.EncodeToString(args.GetTxid()), index)
	if err != nil {
		return nil
	}

	serialNoSecretRootSeed := args.GetSerialNoSecretRootSeed()

	ringBlockDescs := args.GetRingBlockDescs()
	serializedRingBlockDescs := make([][]byte, len(ringBlockDescs))
	for i := 0; i < len(ringBlockDescs); i++ {
		serializedRingBlockDescs[i] = ringBlockDescs[i].GetBinData()
	}

	// Do real work.
	serialNumbers, err := core.GenerateCoinSerialNumberByRootSeeds([]*core.OutPoint{outpoint}, serializedRingBlockDescs, serialNoSecretRootSeed)
	if err != nil {
		return nil
	}

	// Marshal result and return it.
	result := &pb.GenerateCoinSerialNumberResult{
		SerialNumber: serialNumbers[0],
	}
	return marshalResultAndPackToRetData(result)
}

//export GetFingerprintFromCoinAddress
func GetFingerprintFromCoinAddress(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.GetFingerprintFromCoinAddressArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Prepare data.
	coinAddressBytes := args.GetCoinAddress()

	// Do real work.
	coinAddress, err := core.NewCoinAddress(coinAddressBytes)
	if err != nil {
		return nil
	}

	// Marshal result and return it.
	result := &pb.GetFingerprintFromCoinAddressResult{
		Fingerprint: coinAddress.Fingerprint(),
	}
	return marshalResultAndPackToRetData(result)
}

//export DecodeCoinAddressFromSerializedTxOutData
func DecodeCoinAddressFromSerializedTxOutData(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	// Unmarshal args.
	args := &pb.DecodeCoinAddressFromSerializedTxOutDataArgs{}
	if err := proto.Unmarshal(argsData, args); err != nil {
		return nil
	}

	// Prepare data.
	txVersion := args.GetTxVersion()
	serializedTxOutData := args.GetSerializedTxOutData()

	// Do real work.
	coinAddress, err := core.DecodeCoinAddressFromSerializedTxOutData(txVersion, serializedTxOutData)
	if err != nil {
		return nil
	}

	// Marshal result and return it.
	result := &pb.DecodeCoinAddressFromSerializedTxOutDataResult{
		CoinAddress: coinAddress.Data(),
	}
	return marshalResultAndPackToRetData(result)
}
