package abelian

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"github.com/pqabelian/abelian-sdk-go-v2/abelian/crypto"
)

const (
	SHORT_ABEL_ADDRESS_LENGTH    = 66
	SHORT_ABEL_ADDRESS_V2_LENGTH = 68
)

// ShortAbelAddress define short address
type ShortAbelAddress struct {
	data []byte
}

func (address *ShortAbelAddress) Data() []byte {
	return address.data
}

func (address *ShortAbelAddress) Validate() error {
	if address == nil {
		return crypto.ErrInvalidAddress
	}
	if len(address.data) != SHORT_ABEL_ADDRESS_LENGTH && len(address.data) != SHORT_ABEL_ADDRESS_V2_LENGTH {
		return fmt.Errorf("short abel address data length is not %d or %d", SHORT_ABEL_ADDRESS_LENGTH, SHORT_ABEL_ADDRESS_V2_LENGTH)
	}

	if address.data[0] != 0xab {
		return fmt.Errorf("short abel address data is not prefixed with 0xab")
	}

	if len(address.data) == SHORT_ABEL_ADDRESS_LENGTH {
		if address.data[1] < 0xe1 || address.data[1] > 0xf0 {
			return fmt.Errorf("short abel address chain id is not in range [0, 15]")
		}
	} else if address.data[1] != 0xe0 {
		return fmt.Errorf("invalid v2 short abel address prefix")
	}

	return nil
}

// NewShortAbelAddress
func NewShortAbelAddress(chainID NetworkID, fingerprint []byte, abelAddressHash []byte) (*ShortAbelAddress, error) {
	if chainID > 15 || len(fingerprint) != sha256.Size || len(abelAddressHash) != sha256.Size {
		return nil, crypto.ErrInvalidAddress
	}
	saData := make([]byte, 0, SHORT_ABEL_ADDRESS_LENGTH)
	saData = append(saData, 0xab, 0xe1+byte(chainID))
	saData = append(saData, fingerprint...)
	saData = append(saData, abelAddressHash...)

	return &ShortAbelAddress{data: saData}, nil
}

type MetaData struct {
	Version      uint8
	NetID        NetworkID
	CryptoScheme crypto.CryptoScheme
	PrivacyLevel crypto.PrivacyLevel
}

func (metadata *MetaData) Validate() error {
	if metadata == nil {
		return errors.New("short address metadata is required")
	}
	if metadata.Version > 15 {
		return errors.New("invalid version for short address")
	}
	if metadata.NetID > 15 {
		return fmt.Errorf("invalid abelian network id")
	}
	if metadata.CryptoScheme > 3 {
		return fmt.Errorf("invalid crypto scheme")
	}
	if metadata.PrivacyLevel > 3 {
		return fmt.Errorf("invalid privacy level")
	}
	return nil
}
func (metadata *MetaData) Bytes() ([]byte, error) {
	if err := metadata.Validate(); err != nil {
		return nil, err
	}
	firstBytes := uint8(metadata.NetID)&0x0F | ((metadata.Version & 0x0F) << 4)
	secondBytes := 0x00<<4 | ((uint8(metadata.CryptoScheme) & 0x03) << 2) | ((uint8(metadata.PrivacyLevel) & 0x03) << 0)
	return []byte{firstBytes, secondBytes}, nil
}
func NewShortAbelAddressV2(metadata *MetaData, fingerprint []byte, cryptoAddressHash []byte) (*ShortAbelAddress, error) {
	if len(fingerprint) != sha256.Size || len(cryptoAddressHash) != sha256.Size {
		return nil, crypto.ErrInvalidAddress
	}
	bytesForMetaData, err := metadata.Bytes()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", crypto.ErrInvalidAddress, err)
	}
	saData := make([]byte, 0, SHORT_ABEL_ADDRESS_V2_LENGTH)
	saData = append(saData, 0xab, 0xe0)
	saData = append(saData, bytesForMetaData...) // metadata

	saData = append(saData, fingerprint...)
	saData = append(saData, cryptoAddressHash...)

	return &ShortAbelAddress{data: saData}, nil
}

func GetShortAbelAddressFromAbelAddress(address *AbelAddress) (*ShortAbelAddress, error) {
	if err := address.Validate(); err != nil {
		return nil, err
	}
	hash := sha256.Sum256(address.data)

	if address.cryptoAddress.GetCryptoScheme() == crypto.CryptoSchemePQRingCT {
		return NewShortAbelAddress(
			address.GetNetID(),
			address.GetCryptoAddress().GetCoinAddress().Fingerprint(),
			hash[:],
		)
	} else if address.cryptoAddress.GetCryptoScheme() == crypto.CryptoSchemePQRingCTX {
		metadata := &MetaData{
			Version:      1,
			NetID:        address.GetNetID(),
			CryptoScheme: address.GetCryptoAddress().GetCryptoScheme(),
			PrivacyLevel: address.GetCryptoAddress().GetPrivacyLevel(),
		}
		return NewShortAbelAddressV2(metadata, address.GetCryptoAddress().GetCoinAddress().Fingerprint(),
			hash[:])
	}
	return nil, errors.New("unsupported abel address")

}
