package main

import (
	"encoding/hex"
	"fmt"
	"slices"
	"sort"

	"github.com/pqabelian/abelian-sdk-go-v2/abelian"
	"github.com/pqabelian/abelian-sdk-go-v2/abelian/crypto"
	"github.com/pqabelian/abelian-sdk-go-v2/examples/common"
	"github.com/pqabelian/abelian-sdk-go-v2/examples/database"
)

var client *abelian.Client

func init() {
	client = common.Client
}

func main() {
	identifier, err := abelian.NewAutId("502907f054bf03f44247fcbe48a82315d25c2e2472a3b0f65881c3b45b44d22d")
	if err != nil {
		panic(err)
	}

	// here get aut medata for privacy type
	metadata, err := database.LoadCTAUTMetadata(identifier.String())
	if err != nil {
		panic(err)
	}

	autAccountID := 14
	autAccount, err := database.LoadAccountByID(int64(autAccountID))
	if err != nil {
		panic("fail to load aut account")
	}

	// And then generated address
	haloAbelAddress, err := autAccount.GenerateAbelAddress()
	if err != nil {
		panic("fail to generated change address for account")
	}
	innaAbelAddress, err := autAccount.GenerateAbelAddress()
	if err != nil {
		panic("fail to generated change address for account")
	}

	// Note that the order is important, it must keep consistent with the order in recipients
	autRecipientAddresses := [][]byte{
		haloAbelAddress,
		innaAbelAddress,
	}
	autRecipientValues := []uint64{20, 50}

	targetAUTTokenValue := uint64(0)
	// [IMPORTANT] sort the CT-AUT tokens: CT-Token > Plain Token
	// For simplicity, we make it already for output
	autRecipients := make([]*abelian.Recipient, 0, len(autRecipientAddresses))
	// Note that the order is important, it must keep consistent with the order in recipients
	abelRecipientAddresses := make([][]byte, 0, len(autRecipientAddresses))
	for i := 0; i < len(autRecipientAddresses); i++ {
		abelAddress, _ := abelian.NewAbelAddress(autRecipientAddresses[i])

		recipient := &abelian.Recipient{
			CryptoAddress: *abelAddress.GetCryptoAddress(),
			Value:         autRecipientValues[i],
			HideValue:     false,
		}

		if metadata.PrivacyType == uint8(abelian.AutPrivacyTypeUnlimited) {
			// unlimited privacy type, all recipients are public / hidden
		} else if metadata.PrivacyType == uint8(abelian.AutPrivacyTypeLimitedPublic) {
			recipient.HideValue = false
		} else if metadata.PrivacyType == uint8(abelian.AutPrivacyTypeLimitedHidden) {
			recipient.HideValue = true
		} else {
			panic("unsupported privacy type")
		}

		if recipient.HideValue {
			// prepend
			autRecipients = slices.Insert(autRecipients, 0, recipient)
			abelRecipientAddresses = slices.Insert(abelRecipientAddresses, 0, autRecipientAddresses[i])
		} else {
			// append
			autRecipients = append(autRecipients, recipient)
			abelRecipientAddresses = append(abelRecipientAddresses, autRecipientAddresses[i])
		}

		targetAUTTokenValue += autRecipientValues[i]
	}

	// Load CT-AUT Tokens of specified account
	autTokens, err := database.LoadCTAUTTokenByAccountID(int64(autAccountID), identifier.String(), false)
	if err != nil {
		panic(err)
	}

	selectedAUTTokens := make([]*database.Token, 0, len(autTokens))
	selectedAUTValue := uint64(0)
	for _, token := range autTokens {
		if selectedAUTValue >= targetAUTTokenValue {
			break
		}

		selectedAUTTokens = append(selectedAUTTokens, token)
		selectedAUTValue += token.Value
	}
	if selectedAUTValue < targetAUTTokenValue {
		panic("CT-Token token value is not enough for transfer")
	}
	if selectedAUTValue-targetAUTTokenValue != 0 {
		autChangeAddress, err := autAccount.GenerateAbelAddress()
		if err != nil {
			panic("fail to generated change address for account")
		}

		changeAddress, _ := abelian.NewAbelAddress(autChangeAddress)

		autRecipient := &abelian.Recipient{
			CryptoAddress: *changeAddress.GetCryptoAddress(),
			Value:         selectedAUTValue - targetAUTTokenValue,
			HideValue:     false,
		}
		if metadata.PrivacyType == uint8(abelian.AutPrivacyTypeUnlimited) {
			// unlimited privacy type, all recipients are public / hidden
		} else if metadata.PrivacyType == uint8(abelian.AutPrivacyTypeLimitedPublic) {
			autRecipient.HideValue = false
		} else if metadata.PrivacyType == uint8(abelian.AutPrivacyTypeLimitedHidden) {
			autRecipient.HideValue = true
		} else {
			panic("unsupported privacy type")
		}

		if autRecipient.HideValue {
			// prepend
			autRecipients = slices.Insert(autRecipients, 0, autRecipient)
			abelRecipientAddresses = slices.Insert(abelRecipientAddresses, 0, autChangeAddress)
		} else {
			// append
			autRecipients = append(autRecipients, autRecipient)
			abelRecipientAddresses = append(abelRecipientAddresses, autChangeAddress)
		}
	}

	// [IMPORTANT] sort the CT-AUT input/output tokens: CT-Token > Plain Token
	// For simplicity, we make it already for output
	sort.SliceStable(selectedAUTTokens, func(i, j int) bool {
		if selectedAUTTokens[i].TokenType == uint8(crypto.AutTokenTypeHidden) &&
			selectedAUTTokens[j].TokenType == uint8(crypto.AutTokenTypePublic) {
			return true
		}
		return false
	})

	autInputDescs := make([]*abelian.InputTokenDesc, len(selectedAUTTokens))
	for i, token := range selectedAUTTokens {
		autInputDescs[i] = abelian.NewInputTokenDesc(
			token.Version,
			token.ValueScript,
			token.CryptoValuePK,
			token.CryptoValueSK,
			token.Value,
		)
	}

	// set the host outpoint for each root token
	targetAmount := int64(0)
	// Note that there are 3 types of txOutDescs
	txOutDescsForFully := []*abelian.TxOutDesc{}
	txOutDescsForPseudo := []*abelian.TxOutDesc{}
	txOutDescsForPseudoCT := []*abelian.TxOutDesc{}
	// AUT tokens would be hosted on pseudoCT-privacy
	txOutDescsForAUT := make([]*abelian.TxOutDesc, 0, len(abelRecipientAddresses))
	for _, abelAddress := range abelRecipientAddresses {
		address, _ := abelian.NewAbelAddress(abelAddress)
		txOutDescsForAUT = append(txOutDescsForAUT, &abelian.TxOutDesc{
			AbelAddress: address,
			CoinValue:   1,
		})
		targetAmount += 1
	}

	selectABELAmount := int64(0)
	selectedABELCoinsForAUT := []*database.Coin{}
	// load coins for selected CT-AUT tokens
	for _, token := range selectedAUTTokens {
		coin, err := database.LoadCoinByPoint(token.AccountID, token.TxID, token.Index)
		if err != nil {
			panic(err)
		}
		selectedABELCoinsForAUT = append(selectedABELCoinsForAUT, coin)
		selectABELAmount += coin.Value
	}

	feeAccountID := 17
	feeAccount, err := database.LoadAccountByID(int64(feeAccountID))
	if err != nil {
		panic("fail to load fee account")
	}

	// provide transaction fee from Abelian Coins
	availableCoins := []*database.Coin{}
	for _, accountID := range []int64{int64(feeAccountID)} {
		coins, err := database.LoadCoinByAccountID(accountID)
		if err != nil {
			return
		}

		for _, coin := range coins {
			// skip the special value to avoid unconscious destruction
			if coin.Value == 1 {
				continue
			}
			availableCoins = append(availableCoins, coin)
		}
	}
	if len(availableCoins) == 0 {
		panic(fmt.Errorf("find no coin to spend"))
	}

	// Customized filters to select coins
	// Note that the coin which hosts the CT-AUT token must appear in the front
	sort.SliceStable(availableCoins, func(i, j int) bool {
		// Some custom logic would be applied, such as store the coins of parasitic CT-AUT separately
		return availableCoins[i].Value > availableCoins[j].Value
	})

	selectedCoinsForABEL := []*database.Coin{}
	for i := 0; i < len(availableCoins); i++ {
		// skip the special value
		if availableCoins[i].Value == 1 {
			continue
		}
		if selectABELAmount > targetAmount {
			break
		}

		selectedCoinsForABEL = append(selectedCoinsForABEL, availableCoins[i])
		selectABELAmount += availableCoins[i].Value
	}
	if selectABELAmount < targetAmount {
		panic("not enough coin from fee account to pay for transaction")
	}

	// Build TxInDesc for selectedABELCoinsForAUT
	txInDescsForAUT := []*abelian.TxInDescWithRing{}
	coin2AccountID := map[string]int64{}
	for _, coin := range selectedABELCoinsForAUT {
		ring, err := database.LoadRing(coin.RingID)
		if err != nil {
			panic(err)
		}
		coinIDs := make([]*abelian.CoinID, len(ring.Coins))
		serializedTxOuts := make([][]byte, len(ring.Coins))
		for i := 0; i < len(ring.Coins); i++ {
			coinIDs[i] = ring.Coins[i].ID()
			serializedTxOuts[i] = ring.Coins[i].TxVoutData
		}
		ringDetail, err := abelian.NewCoinRing(ring.RingVersion, ring.RingHeight, ring.RingBlockIDs, coinIDs, serializedTxOuts, ring.IsCoinbase)
		if err != nil {
			panic(err)
		}

		txIndesc := &abelian.TxInDescWithRing{
			BlockHeight: coin.BlockHeight,
			BlockID:     coin.BlockHash,
			TxVersion:   coin.TxVersion,
			TxID:        coin.TxID,
			TxOutIndex:  coin.Index,
			TxOutData:   coin.TxVoutData,
			CoinValue:   coin.Value,
			TxoRing:     ringDetail,
		}

		//fmt.Printf("%#+v", txIndesc)
		txInDescsForAUT = append(txInDescsForAUT, txIndesc)
		coin2AccountID[coin.Coin.ID().String()] = coin.AccountID
	}

	// Build TxInDesc for selectedABELCoinsForFee
	txInDescsForFully := []*abelian.TxInDescWithRing{}
	txInDescsForPseudoCT := []*abelian.TxInDescWithRing{}
	txInDescsForPseudo := []*abelian.TxInDescWithRing{}
	for _, coin := range selectedCoinsForABEL {
		ring, err := database.LoadRing(coin.RingID)
		if err != nil {
			panic(err)
		}
		coinIDs := make([]*abelian.CoinID, len(ring.Coins))
		serializedTxOuts := make([][]byte, len(ring.Coins))
		for i := 0; i < len(ring.Coins); i++ {
			coinIDs[i] = ring.Coins[i].ID()
			serializedTxOuts[i] = ring.Coins[i].TxVoutData
		}
		ringDetail, err := abelian.NewCoinRing(ring.RingVersion, ring.RingHeight, ring.RingBlockIDs, coinIDs, serializedTxOuts, ring.IsCoinbase)
		if err != nil {
			panic(err)
		}

		txIndesc := &abelian.TxInDescWithRing{
			BlockHeight: coin.BlockHeight,
			BlockID:     coin.BlockHash,
			TxVersion:   coin.TxVersion,
			TxID:        coin.TxID,
			TxOutIndex:  coin.Index,
			TxOutData:   coin.TxVoutData,
			CoinValue:   coin.Value,
			TxoRing:     ringDetail,
		}

		// get the privacy level of the coin
		coinAddress, err := crypto.DecodeCoinAddressFromSerializedTxOutData(coin.TxVersion, coin.TxVoutData)
		if err != nil {
			panic(err)
		}
		privacyLevel := coinAddress.PrivacyLevel()

		switch privacyLevel {
		case crypto.PrivacyLevelFullPrivacyPre, crypto.PrivacyLevelFullPrivacyRand:
			txInDescsForFully = append(txInDescsForFully, txIndesc)
			break
		case crypto.PrivacyLevelPseudonymCT:
			txInDescsForPseudoCT = append(txInDescsForPseudoCT, txIndesc)
			break
		case crypto.PrivacyLevelPseudonym:
			txInDescsForPseudo = append(txInDescsForPseudo, txIndesc)
			break
		default:
			panic(fmt.Errorf("unsupported privacy level %d", privacyLevel))
		}

		//fmt.Printf("%#+v", txIndesc)
		coin2AccountID[coin.Coin.ID().String()] = coin.AccountID
	}

	// [IMPORTANT] Sort TxInDesc
	// [Fully]              [PseudoCT-AUT]           [PseudoCT-other]            [Pseudo]
	// txInDescsForFully    txInDescsForAUT          txInDescsForPseudoCT        txInDescsForPseudo
	txInDescs := make([]*abelian.TxInDescWithRing, 0, len(txInDescsForFully)+len(txInDescsForPseudoCT)+len(txInDescsForPseudo))
	txInDescs = append(txInDescs, txInDescsForFully...)
	txInDescs = append(txInDescs, txInDescsForPseudoCT...)
	txInDescs = append(txInDescs, txInDescsForPseudo...)
	err = abelian.SortTxInDescWithRing(txInDescs)
	if err != nil {
		panic(err)
	}

	// Then find the index for txOutDescsForAUT
	inStartIndex := uint8(len(txInDescsForFully))
	txInDescs = slices.Insert(txInDescs, len(txInDescsForFully), txInDescsForAUT...)

	// set sender account ID for signing
	senderAccountIDs := make([]int64, 0, len(txInDescs))
	for _, desc := range txInDescs {
		senderAccountIDs = append(senderAccountIDs, coin2AccountID[abelian.NewCoinID(desc.TxID, desc.TxOutIndex).String()])
	}

	// Estimated fee
	tmpTxOutDescs := make([]*abelian.TxOutDesc, 0, len(txOutDescsForFully)+len(txOutDescsForPseudoCT)+len(txOutDescsForPseudo)+len(txOutDescsForAUT))
	tmpTxOutDescs = append(tmpTxOutDescs, txOutDescsForFully...)
	tmpTxOutDescs = append(tmpTxOutDescs, txOutDescsForPseudoCT...)
	tmpTxOutDescs = append(tmpTxOutDescs, txOutDescsForAUT...)
	tmpTxOutDescs = append(tmpTxOutDescs, txOutDescsForPseudo...)
	estimatedTxFee := abelian.EstimateTxFee(txInDescs, tmpTxOutDescs)

	// ABEL change if needed
	if selectABELAmount-targetAmount-estimatedTxFee > 0 {
		feeChangeAddress, err := feeAccount.GenerateAbelAddress()
		if err != nil {
			panic("fail to generated change address for account")
		}

		changeAbelAddress, err := abelian.NewAbelAddress(feeChangeAddress)
		if err != nil {
			panic("invalid abel address")
		}
		if changeAbelAddress.GetNetID() != common.GetNetworkID() {
			panic("change address with unmatched network id")
		}

		// with above configuration, the change will be a pseudoCT-privacy output
		txOutDescsForPseudoCT = append(txOutDescsForPseudoCT, &abelian.TxOutDesc{
			AbelAddress: changeAbelAddress,
			CoinValue:   selectABELAmount - targetAmount - estimatedTxFee,
		})
	}

	// [IMPORTANT] sort txOutDescs
	txOutDescs := make([]*abelian.TxOutDesc, 0, len(txOutDescsForFully)+len(txOutDescsForPseudoCT)+len(txOutDescsForPseudo))
	txOutDescs = append(txOutDescs, txOutDescsForFully...)
	txOutDescs = append(txOutDescs, txOutDescsForPseudoCT...)
	txOutDescs = append(txOutDescs, txOutDescsForPseudo...)
	// [IMPORTANT] sort txOutDescs, note that the order should be
	// 1. fully-privacy / 2. pseudoCT-privacy / 3. pseudo-privacy
	// 2. the inner order would be kept while sorting
	err = abelian.SortTxOutDesc(txOutDescs)
	if err != nil {
		panic(err)
	}

	// Find the outStartIndex for txOutDescsForAUT
	// [Fully]               [PseudoCT-AUT]            [PseudoCT-other]             [Pseudo]
	// txOutDescsForFully    txOutDescsForAUT          txOutDescsForPseudoCT        txOutDescsForPseudo
	outStartIndex := uint8(len(txOutDescsForFully))
	txOutDescs = slices.Insert(txOutDescs, len(txOutDescsForFully), txOutDescsForAUT...)

	// Note that inStartIndex / outStartIndex is the index of the first input/output for CT-AUT transfer,
	// which is used to generate the transfer script
	// Note that the txInDescs and txOutDescs are already sorted, so the inStartIndex / outStartIndex is correct
	txMemo, autWitness, err := abelian.CreateCTAUTTransferScript(
		abelian.AutScriptVersion,
		identifier,
		inStartIndex, autInputDescs,
		outStartIndex, autRecipients,
		[]byte("first transfer to for halo and inna"),
	)
	if err != nil {
		panic(err)
	}

	//  Make an unsigned transaction
	txDesc := abelian.NewTxDescWithRingWithMemo(txInDescs, txOutDescs, estimatedTxFee, txMemo)
	unsignedRawTx, err := abelian.GenerateUnsignedRawTxWithRing(txDesc)
	if err != nil {
		panic(fmt.Errorf("fail to generate unsigned raw tx: %v", err))
	}
	unsignedRawTx.AutWitness = autWitness
	//fmt.Println(unsignedRawTx)

	rawTxTemplate, err := abelian.PrepareAuthorizeTransferTx(unsignedRawTx)
	if err != nil {
		panic(fmt.Errorf("fail to prepare authorize transfer tx: %v", err))
	}

	// assert
	if len(txInDescsForFully) != 0 {
		panic("the txInDescsForFully should be empty for CT-AUT transfer")
	}
	if len(txInDescs) != len(txInDescsForAUT)+len(txInDescsForPseudoCT) { // hold in this example
		panic("the txInDescs should be equal to the sum of txInDescsForAUT and txInDescsForPseudoCT for CT-AUT transfer")
	}
	if len(txOutDescsForFully) != 0 {
		panic("the txOutDescsForFully should be empty for CT-AUT transfer")
	}
	if len(txOutDescs) != len(txOutDescsForAUT)+len(txOutDescsForPseudoCT) { // hold in this example
		panic("the txOutDescs should be equal to the sum of txOutDescsForAUT and txOutDescsForPseudoCT for CT-AUT transfer")
	}

	serializedAddressPublicKeyForSingles := make([][]byte, 0, len(txOutDescsForPseudoCT))
	serializedSimpleSignatures := make([][]byte, 0, len(txOutDescsForPseudoCT))
	// AUT account would sign the transaction
	for i := 0; i < len(txInDescsForAUT); i++ {
		if senderAccountIDs[i] != int64(autAccountID) {
			panic(fmt.Errorf("unexpected sender account id for AUT input"))
		}
		serializedAddressPublicKeyForSingleAUT, serializedSimpleSignatureAUT, err := abelian.AuthorizeRawTransferTx(unsignedRawTx, rawTxTemplate, 0, autAccount.Account)
		if err != nil {
			panic(fmt.Errorf("aut account fail to authorize raw transfer tx: %v", err))
		}
		serializedAddressPublicKeyForSingles = append(serializedAddressPublicKeyForSingles, serializedAddressPublicKeyForSingleAUT)
		serializedSimpleSignatures = append(serializedSimpleSignatures, serializedSimpleSignatureAUT)
	}

	// Fee account would sign the transaction
	for j := 0; j < len(txInDescsForPseudoCT); j++ {
		if senderAccountIDs[len(txInDescsForAUT)+j] != int64(feeAccountID) {
			panic(fmt.Errorf("unexpected sender account id for Fee input"))
		}
		serializedAddressPublicKeyForSingleFee, serializedSimpleSignatureFee, err := abelian.AuthorizeRawTransferTx(unsignedRawTx, rawTxTemplate, 1, feeAccount.Account)
		if err != nil {
			panic(fmt.Errorf("fee account fail to authorize raw transfer tx: %v", err))
		}
		serializedAddressPublicKeyForSingles = append(serializedAddressPublicKeyForSingles, serializedAddressPublicKeyForSingleFee)
		serializedSimpleSignatures = append(serializedSimpleSignatures, serializedSimpleSignatureFee)
	}

	signedRawTx, err := abelian.AssembleAuthorizedRawTransferTx(
		rawTxTemplate,
		serializedAddressPublicKeyForSingles,
		serializedSimpleSignatures,
		autWitness,
	)
	if err != nil {
		panic(fmt.Errorf("fail to assemble authorized raw transfer tx: %v", err))
	}
	//fmt.Println("Signed transaction: ", signedRawTx.TxID)

	// Broadcast signed transaction
	returnedTxHash, err := client.SendRawTx(hex.EncodeToString(signedRawTx.Data))
	if err != nil {
		panic(fmt.Errorf("fail to send raw tx: %v", err))
	}

	// assert equal
	if returnedTxHash != signedRawTx.TxID {
		panic(fmt.Errorf("unmatched tx id"))
	}
	fmt.Println("Submit transaction: ", returnedTxHash)

	//_, err = database.InsertTx(returnedTxHash, 0, hex.EncodeToString(unsignedRawTx.Data), senderAccountIDs, hex.EncodeToString(signedRawTx.Data))
	//if err != nil {
	//	panic(err)
	//}
	//// mark coin spent
	//for _, coin := range selectedCoinsForAUT {
	//	err = database.SpendCoin(coin.ID)
	//	if err != nil {
	//		panic(fmt.Errorf("fail to mark coin spent: %v", err))
	//	}
	//}
	//for _, coin := range selectedCoinsForABEL {
	//	err = database.SpendCoin(coin.ID)
	//	if err != nil {
	//		panic(fmt.Errorf("fail to mark coin spent: %v", err))
	//	}
	//}
	//// mark token spent
	//for _, token := range selectedTokens {
	//	err = database.SpendToken(token.ID)
	//	if err != nil {
	//		panic(fmt.Errorf("fail to mark token spent: %v", err))
	//	}
	//}
}
