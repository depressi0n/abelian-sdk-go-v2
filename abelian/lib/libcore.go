package main

/*
#include <memory.h>
*/
import "C"

import (
	"encoding/hex"

	"github.com/pqabelian/abelian-sdk-go-v2/abelian"
	core "github.com/pqabelian/abelian-sdk-go-v2/abelian/crypto"
	pb "github.com/pqabelian/abelian-sdk-go-v2/abelian/lib/proto"

	"errors"
	"unsafe"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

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
	cryptoSeed, err := core.GenerateSeed(core.CryptoSchemePQRingCTX, core.PrivacyLevel(args.GetPrivacyLevel()))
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
	cryptoSeed, err := core.NewRootSeeds(
		core.CryptoSchemePQRingCTX,
		core.PrivacyLevel(args.GetPrivacyLevel()),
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
	cryptoSeed, err := core.NewRootSeeds(
		core.CryptoSchemePQRingCTX,
		core.PrivacyLevel(args.GetPrivacyLevel()),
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
	accountPrivacyLevel := args.GetAccountPrivacyLevel()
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
	if core.PrivacyLevel(accountPrivacyLevel) == privacyLevel {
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
		txInDesc := newTxInDescFromMessage(txInDescMessage)
		txInDescs = append(txInDescs, txInDesc)
	}

	// Create txOutDescs.
	txOutDescMessages := args.GetTxOutDescs()
	txOutDescs := make([]*abelian.TxOutDesc, 0, len(txOutDescMessages))
	for _, txOutDescMessage := range txOutDescMessages {
		txOutDesc, err := newTxOutDescFromMessage(txOutDescMessage)
		if err != nil {
			return nil, err
		}
		txOutDescs = append(txOutDescs, txOutDesc)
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

func newTxInDescFromMessage(txInDescMessage *pb.TxInDescMessage) *abelian.TxInDesc {
	return &abelian.TxInDesc{
		BlockHeight:      txInDescMessage.GetHeight(),
		BlockID:          hex.EncodeToString(txInDescMessage.GetBlockID()),
		TxVersion:        txInDescMessage.GetTxVersion(),
		TxID:             hex.EncodeToString(txInDescMessage.GetTxID()),
		TxOutIndex:       uint8(txInDescMessage.GetIndex()),
		TxOutData:        txInDescMessage.GetTxOutData(),
		CoinValue:        txInDescMessage.GetValue(),
		CoinSerialNumber: txInDescMessage.GetCoinSerialNumber(),
	}
}

func newTxOutDescFromMessage(txOutDescMessage *pb.TxOutDescMessage) (*abelian.TxOutDesc, error) {
	abelAddress, err := abelian.NewAbelAddress(txOutDescMessage.GetAbelAddress())
	if err != nil {
		return nil, err
	}
	return &abelian.TxOutDesc{
		AbelAddress: abelAddress,
		CoinValue:   txOutDescMessage.GetValue(),
	}, nil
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

	signerCryptoSeeds := make([][]byte, numCryptoSeeds)
	for i := 0; i < len(privacyLevels); i++ {
		rootSeeds, err := core.NewRootSeeds(core.CryptoSchemePQRingCTX, core.PrivacyLevel(privacyLevels[i]),
			spendKeyRootSeeds[i],
			serialNoKeyRootSeeds[i],
			viewKeyRootSeeds[i],
			detectorRootKeys[i])
		if err != nil {
			return nil, err
		}
		signerCryptoSeeds[i], err = rootSeeds.Serialize()
		if err != nil {
			return nil, err
		}
	}
	return signerCryptoSeeds, nil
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
	outpoint, err := core.NewOutPointFromTxId(hex.EncodeToString(args.GetTxid()), uint8(args.GetIndex()))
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
