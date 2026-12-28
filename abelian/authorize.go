package abelian

import (
	"bytes"

	api "github.com/abesuite/abec/sdkapi/v2"
)

func PrepareAuthorizeTransferTx(unsignedRawTx *UnsignedRawTx) (serializedRawTxTemplate []byte, err error) {
	serializedTransferTxRequestDesc := unsignedRawTx.Data
	rawTransferTxTemplate, err := api.CreateOfflineTransferTxTemplate(serializedTransferTxRequestDesc)
	if err != nil {
		return nil, err
	}
	rawTransferTxTemplate.AutWitness = unsignedRawTx.AutWitness

	buffer := bytes.NewBuffer(make([]byte, 0, rawTransferTxTemplate.SerializeSize()))
	err = rawTransferTxTemplate.Serialize(buffer)
	if err != nil {
		return nil, err
	}

	return buffer.Bytes(), err
}

func AuthorizeRawTransferTx(
	unsignedRawTx *UnsignedRawTx,
	serializedRawTxTemplate []byte,
	signIdx uint8, signerAccount Account) (serializedAddressPublicKeyForSingle []byte, serializedSimpleSignatureMLP []byte, err error) {

	serializedTransferTxRequestDesc := unsignedRawTx.Data

	accountType := signerAccount.AccountType()
	switch accountType {
	case AccountTypeSeeds:
		signerViewAccount, ok := signerAccount.(*RootSeedAccount)
		if !ok {
			return nil, nil, ErrInvalidAccountType
		}
		coinSerialNumberKeyMaterial, coinValueKeyMaterial, coinDetectorKeyMaterial := signerAccount.ViewKeyMaterial()
		coinSpendSecretKeyMaterial := signerAccount.SpendKeyMaterial()
		rootSeed := api.NewRootSeed(
			signerViewAccount.cryptoScheme,
			signerViewAccount.privacyLevel,
			coinSpendSecretKeyMaterial,
			coinSerialNumberKeyMaterial,
			coinValueKeyMaterial,
			coinDetectorKeyMaterial,
		)

		return api.AuthorizeRawTransferTx(
			serializedTransferTxRequestDesc,
			serializedRawTxTemplate,
			signIdx,
			rootSeed,
		)
	default:
		return nil, nil, ErrInvalidAccountType
	}
}

func AssembleAuthorizedRawTransferTx(
	serializedRawTxTemplate []byte,
	serializedAddressPublicKeyForSingles [][]byte,
	serializedSimpleSignatureMLPs [][]byte,
	autWitness []byte,
) (*SignedRawTx, error) {

	serializedTxFull, txid, err := api.AssembleAuthorizedRawTransferTx(
		serializedRawTxTemplate,
		serializedAddressPublicKeyForSingles,
		serializedSimpleSignatureMLPs,
		autWitness,
	)
	if err != nil {
		return nil, err
	}

	return &SignedRawTx{
		Data: serializedTxFull,
		TxID: txid.String(),
	}, nil
}
