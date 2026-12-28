package main

import "C"

import (
	"bytes"
	"io"
	"math"

	"github.com/abesuite/abec/abecryptox/abecryptoxparam"
	"github.com/abesuite/abec/chainhash"
	api "github.com/abesuite/abec/sdkapi/v2"
	"github.com/abesuite/abec/wire"
	"github.com/pqabelian/abelian-sdk-go-v2/abelian"
	core "github.com/pqabelian/abelian-sdk-go-v2/abelian/crypto"
	pb "github.com/pqabelian/abelian-sdk-go-v2/abelian/lib/proto"
	"google.golang.org/protobuf/proto"
)

// Bound both counts before the SDK allocates its input and output slices.
// Each PseudonymCT input contains a ring ID, a one-member ring and index zero.
func validAuthorizationRequest(data []byte) bool {
	r := bytes.NewReader(data)
	maxInputs, err := abecryptoxparam.GetTxInputMaxNumForSingle(wire.TxVersion)
	if err != nil {
		return false
	}
	inputs, err := api.ReadVarInt(r)
	if err != nil || inputs == 0 || inputs > uint64(maxInputs) {
		return false
	}
	for range inputs {
		var id wire.RingId
		var ring wire.TxoRing
		if _, err := io.ReadFull(r, id[:]); err != nil {
			return false
		}
		if err := ring.Deserialize(r); err != nil || len(ring.TxOuts) != 1 || id != ring.RingId() {
			return false
		}
		if index, err := r.ReadByte(); err != nil || index != 0 {
			return false
		}
	}
	maxOutputs, err := abecryptoxparam.GetTxOutputMaxNumForSingle(wire.TxVersion)
	if err != nil {
		return false
	}
	outputs, err := api.ReadVarInt(r)
	return err == nil && outputs > 0 && outputs <= uint64(maxOutputs)
}

func validAuthorizationTemplate(data []byte, minInputs int) bool {
	r := bytes.NewReader(data)
	var tx wire.MsgTxAbe
	return tx.DeserializeNoWitness(r) == nil && r.Len() == 0 &&
		len(tx.TxIns) >= minInputs && len(tx.TxOuts) > 0
}

//export PrepareAuthorizeTransferTx
func PrepareAuthorizeTransferTx(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	var args pb.PrepareAuthorizeTransferTxArgs
	if err := proto.Unmarshal(argsData, &args); err != nil {
		return nil
	}
	if len(args.AutWitness) > int(abecryptoxparam.MaxAllowedAutWitnessSize) || !validAuthorizationRequest(args.SerializedTxRequest) {
		return nil
	}
	template, err := abelian.PrepareAuthorizeTransferTx(&abelian.UnsignedRawTx{
		Data: args.SerializedTxRequest, AutWitness: args.AutWitness,
	})
	if err != nil {
		return nil
	}
	return marshalResultAndPackToRetData(&pb.PrepareAuthorizeTransferTxResult{SerializedRawTxTemplate: template})
}

//export AuthorizeRawTransferTx
func AuthorizeRawTransferTx(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	var args pb.AuthorizeRawTransferTxArgs
	if err := proto.Unmarshal(argsData, &args); err != nil {
		return nil
	}
	if args.ChainID < 0 || args.ChainID > int32(abelian.SimNet) || args.SignIdx < 0 || args.SignIdx > math.MaxUint8 ||
		!validAuthorizationRequest(args.SerializedTxRequest) || !validAuthorizationTemplate(args.SerializedRawTxTemplate, int(args.SignIdx)+1) {
		return nil
	}
	seeds, err := core.NewRootSeeds(core.CryptoSchemePQRingCTX, core.PrivacyLevelPseudonymCT,
		args.SpendKeyRootSeed, nil, args.ViewKeyRootSeed, args.DetectorRootKey)
	if err != nil {
		return nil
	}
	key, signature, err := abelian.AuthorizeRawTransferTx(&abelian.UnsignedRawTx{Data: args.SerializedTxRequest},
		args.SerializedRawTxTemplate, uint8(args.SignIdx), signerAccount(abelian.NetworkID(args.ChainID), seeds))
	if err != nil {
		return nil
	}
	return marshalResultAndPackToRetData(&pb.AuthorizeRawTransferTxResult{
		SerializedAddressPublicKeyForSingle: key,
		SerializedSimpleSignatureMLP:        signature,
	})
}

//export AssembleAuthorizedRawTransferTx
func AssembleAuthorizedRawTransferTx(argsData []byte) (ret *C.char) {
	defer recoverResult(&ret)
	var args pb.AssembleAuthorizedRawTransferTxArgs
	if err := proto.Unmarshal(argsData, &args); err != nil {
		return nil
	}
	count := len(args.Authorizations)
	if count == 0 || len(args.AutWitness) > int(abecryptoxparam.MaxAllowedAutWitnessSize) ||
		!validAuthorizationTemplate(args.SerializedRawTxTemplate, count) {
		return nil
	}
	keys := make([][]byte, count)
	signatures := make([][]byte, count)
	for i, authorization := range args.Authorizations {
		keys[i] = authorization.GetSerializedAddressPublicKeyForSingle()
		signatures[i] = authorization.GetSerializedSimpleSignatureMLP()
		if len(keys[i]) == 0 || len(signatures[i]) == 0 {
			return nil
		}
	}
	signed, err := abelian.AssembleAuthorizedRawTransferTx(args.SerializedRawTxTemplate, keys, signatures, args.AutWitness)
	if err != nil || !validTransferWitness(signed.Data, args.AutWitness, false) {
		return nil
	}
	txid, err := chainhash.NewHashFromStr(signed.TxID)
	if err != nil {
		return nil
	}
	return marshalResultAndPackToRetData(&pb.AssembleAuthorizedRawTransferTxResult{Data: signed.Data, Txid: txid[:]})
}
