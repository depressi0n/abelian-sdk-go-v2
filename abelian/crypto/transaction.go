package crypto

import (
	"fmt"
	"os"

	api "github.com/abesuite/abec/sdkapi/v2"
	"github.com/pqabelian/abelian-sdk-go-v2/abelian/internal/txrequest"
)

func GenerateTransferTransactionByRootSeeds(transactionRequest []byte, serializedCryptoSeeds [][]byte) ([]byte, []byte, error) {
	if err := txrequest.ValidateRootSeedCount(transactionRequest, len(serializedCryptoSeeds)); err != nil {
		return nil, nil, err
	}
	apiCryptoSeeds := make([]*api.CryptoRootSeed, len(serializedCryptoSeeds))
	for i, serializedSeeds := range serializedCryptoSeeds {
		currentRootSeed, err := deserializeSeed(serializedSeeds)
		if err != nil {
			return nil, nil, err
		}
		if currentRootSeed.seedsType != seedsTypeRoot {
			return nil, nil, fmt.Errorf("transaction input %d: %w", i, ErrMismatchedSeedType)
		}
		apiCryptoSeeds[i] = api.NewRootSeed(
			currentRootSeed.cryptoScheme,
			currentRootSeed.privacyLevel,
			currentRootSeed.coinSpendKeySeed,
			currentRootSeed.coinSerialNumberKeySeed,
			currentRootSeed.coinValueKeySeed,
			currentRootSeed.coinDetectorKey,
		)
	}

	// TODO: use unified environment variables
	txVersion := api.TxVersion
	switchToMLP, _ := os.LookupEnv("ABELIAN_SDK_SWITCH_TX_MLPAUT_VERSION")
	if switchToMLP != "" {
		txVersion = api.TxVersionV2
	}

	serializedTxFull, txId, err := api.CreateTransferTxByRootSeed(txVersion, transactionRequest, apiCryptoSeeds)
	if err != nil {
		return nil, nil, err
	}
	return serializedTxFull, txId[:], nil
}
