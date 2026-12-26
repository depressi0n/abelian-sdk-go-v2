package main

import (
	"encoding/hex"
	"fmt"
	"log"
	"os"

	"github.com/pqabelian/abelian-sdk-go-v2/abelian"
	"github.com/pqabelian/abelian-sdk-go-v2/abelian/crypto"
	"github.com/pqabelian/abelian-sdk-go-v2/examples/common"
)

// GetSenderFingerprintWithTransaction returns the distinct coin address
// fingerprints of the outputs consumed by a CTAUT transfer, in input order.
func GetSenderFingerprintWithTransaction(tx *abelian.Tx) ([]string, error) {
	if tx == nil {
		return nil, fmt.Errorf("missing transaction")
	}
	serializedTx, err := hex.DecodeString(tx.Hex)
	if err != nil {
		return nil, fmt.Errorf("decode transaction: %w", err)
	}
	script, err := abelian.ExtractAutScriptFromHostTx(serializedTx)
	if err != nil {
		return nil, err
	}
	if script == nil || script.Type() != abelian.CTAUTTypeTransfer {
		return nil, fmt.Errorf("expected a CTAUT transfer")
	}

	outpoints, err := abelian.GetConsumedTokenOutpoint(script)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(outpoints))
	fingerprints := make([]string, 0, len(outpoints))
	for _, token := range outpoints {
		prev, err := common.Client.GetRawTx(token.TxHash)
		if err != nil {
			return nil, fmt.Errorf("fetch previous transaction %s: %w", token.TxHash, err)
		}
		if prev == nil || int(token.Index) >= len(prev.Vout) || prev.Vout[token.Index] == nil {
			return nil, fmt.Errorf("missing output %s:%d", token.TxHash, token.Index)
		}
		data, err := hex.DecodeString(prev.Vout[token.Index].Script)
		if err != nil {
			return nil, fmt.Errorf("decode output %s:%d: %w", token.TxHash, token.Index, err)
		}
		address, err := crypto.DecodeCoinAddressFromSerializedTxOutData(prev.Version, data)
		if err != nil {
			return nil, fmt.Errorf("read address from %s:%d: %w", token.TxHash, token.Index, err)
		}
		fingerprint := hex.EncodeToString(address.Fingerprint())
		if !seen[fingerprint] {
			seen[fingerprint] = true
			fingerprints = append(fingerprints, fingerprint)
		}
	}
	return fingerprints, nil
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: autsender <txid> [txid ...]")
	}
	for _, txID := range os.Args[1:] {
		tx, err := common.Client.GetRawTx(txID)
		if err != nil {
			log.Fatalf("fetch transaction: %v", err)
		}
		fingerprints, err := GetSenderFingerprintWithTransaction(tx)
		if err != nil {
			log.Fatalf("get sender fingerprints: %v", err)
		}
		fmt.Printf("%s has %d distinct sender fingerprints\n", txID, len(fingerprints))
		for _, fingerprint := range fingerprints {
			fmt.Println(fingerprint)
		}
	}
}
