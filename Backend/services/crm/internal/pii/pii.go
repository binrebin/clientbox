// Package pii encrypts caller phone numbers at rest. The key comes from the
// environment; envelope encryption with a cloud KMS is not built yet.
package pii

import (
	"crypto/aes"
	"crypto/cipher"
	"errors"
)

// Box seals values with AES-256-GCM.
type Box struct{ aead cipher.AEAD }

// New needs a 32-byte key.
func New(key []byte) (*Box, error) {
	if len(key) != 32 {
		return nil, errors.New("pii: key must be 32 bytes")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	return &Box{aead}, nil
}

// Seal encrypts plain, bound to vendorID: the result cannot be opened if it is
// copied into another vendor's row.
func (b *Box) Seal(vendorID, plain string) []byte {
	return b.aead.Seal(nil, nil, []byte(plain), []byte(vendorID))
}

// Open reverses Seal. Only the future callback bridge should call it.
func (b *Box) Open(vendorID string, sealed []byte) (string, error) {
	plain, err := b.aead.Open(nil, nil, sealed, []byte(vendorID))
	return string(plain), err
}
