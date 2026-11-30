package abelian

import (
	"bytes"
	"fmt"

	api "github.com/abesuite/abec/sdkapi/v2"
	"github.com/pqabelian/abelian-sdk-go-v2/abelian/crypto"
	abelAddr "github.com/pqabelian/abeutil/address/instanceaddress"
)

const (
	ABEL_ADDRESS_LENGTH_FULL_PRIVACT_PRE = 10729
	ABEL_ADDRESS_LENGTH_RINGCT           = 10859
	ABEL_ADDRESS_LENGTH_PSEUDONYM        = 231
	ABEL_ADDRESS_LENGTH_PSEUDONYM_CT     = 1419
)

// AbelAddress encapsulated crypto address for application layer
type AbelAddress struct {
	data          []byte
	netID         NetworkID
	cryptoAddress *crypto.CryptoAddress
}

func (address *AbelAddress) Data() []byte {
	return address.data
}

func (address *AbelAddress) Validate() error {
	if address == nil {
		return fmt.Errorf("abel address is required")
	}
	if len(address.data) != ABEL_ADDRESS_LENGTH_FULL_PRIVACT_PRE &&
		len(address.data) != ABEL_ADDRESS_LENGTH_RINGCT &&
		len(address.data) != ABEL_ADDRESS_LENGTH_PSEUDONYM &&
		len(address.data) != ABEL_ADDRESS_LENGTH_PSEUDONYM_CT {
		return fmt.Errorf("abel address data length is not one of {%d,%d,%d,%d}",
			ABEL_ADDRESS_LENGTH_FULL_PRIVACT_PRE,
			ABEL_ADDRESS_LENGTH_RINGCT,
			ABEL_ADDRESS_LENGTH_PSEUDONYM,
			ABEL_ADDRESS_LENGTH_PSEUDONYM_CT,
		)
	}

	chainID := address.GetNetID()
	if chainID > SimNet || byte(chainID) != address.data[0] {
		return fmt.Errorf("invalid abel address network ID")
	}

	payload := address.data[:len(address.data)-abelAddr.CheckSumLength()]
	if !bytes.Equal(address.data[len(payload):], abelAddr.CheckSum(payload)) {
		return fmt.Errorf("abel address checksum is not valid")
	}

	cryptoAddress := address.GetCryptoAddress()
	if cryptoAddress == nil || !bytes.Equal(cryptoAddress.Data(), payload[1:]) {
		return fmt.Errorf("invalid abel address payload")
	}
	valid, err := api.CheckCryptoAddress(cryptoAddress.Data())
	if err != nil {
		return fmt.Errorf("invalid crypto address: %w", err)
	}
	if !valid {
		return fmt.Errorf("abel address crypto address is not cryptographically valid")
	}

	return nil
}

func NewAbelAddress(data []byte) (*AbelAddress, error) {
	var abelAddress AbelAddress
	if len(data) <= 1+abelAddr.CheckSumLength() {
		return nil, fmt.Errorf("specified address has invalid length")
	}
	if NetworkID(data[0]) > SimNet {
		return nil, fmt.Errorf("specified address has unknown net ID")
	}
	var err error
	abelAddress.netID = NetworkID(data[0])
	abelAddress.cryptoAddress, err = crypto.NewCryptoAddress(data[1 : len(data)-abelAddr.CheckSumLength()])
	if err != nil {
		return nil, fmt.Errorf("fail to create crypto address: %w", err)
	}
	abelAddress.data = data
	if err := abelAddress.Validate(); err != nil {
		return nil, err
	}
	return &abelAddress, nil
}

func NewAbelAddressFromCryptoAddress(netID NetworkID, cryptoAddress *crypto.CryptoAddress) *AbelAddress {
	instanceAddress := abelAddr.NewInstanceAddress(byte(netID), cryptoAddress.Data())
	serializedInstanceAddress := instanceAddress.Serialize()
	checkSum := abelAddr.CheckSum(serializedInstanceAddress)
	abelAddressData := append(serializedInstanceAddress, checkSum...)

	return &AbelAddress{
		data:          abelAddressData,
		netID:         netID,
		cryptoAddress: cryptoAddress,
	}
}

func (address *AbelAddress) GetNetID() NetworkID {
	return address.netID
}

func (address *AbelAddress) GetCryptoAddress() *crypto.CryptoAddress {
	return address.cryptoAddress
}

func (address *AbelAddress) GetChecksum() []byte {
	if address == nil || len(address.data) < abelAddr.CheckSumLength() {
		return nil
	}
	return bytes.Clone(address.data[len(address.data)-abelAddr.CheckSumLength():])
}
