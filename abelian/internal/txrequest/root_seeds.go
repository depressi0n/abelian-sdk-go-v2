package txrequest

import (
	"bytes"
	"fmt"

	api "github.com/abesuite/abec/sdkapi/v2"
)

// ValidateRootSeedCount checks the request header before calling the pinned abec signer.
func ValidateRootSeedCount(request []byte, seedCount int) error {
	inputCount, err := api.ReadVarInt(bytes.NewReader(request))
	if err != nil {
		return fmt.Errorf("read transaction input count: %w", err)
	}
	if inputCount != uint64(seedCount) {
		return fmt.Errorf("root seed count %d does not match transaction input count %d", seedCount, inputCount)
	}
	return nil
}
