// Package crypto seals small secrets at rest (bank account numbers) with
// AES-256-GCM, so a database dump alone does not leak them.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
)

// Sealer encrypts with one key. ponytail: no key rotation — add a key-id
// byte prefix and a key ring when the first rotation is needed.
type Sealer struct{ aead cipher.AEAD }

// NewSealer takes a 64-char hex key (openssl rand -hex 32).
func NewSealer(hexKey string) (*Sealer, error) {
	k, err := hex.DecodeString(hexKey)
	if err != nil || len(k) != 32 {
		return nil, fmt.Errorf("encryption key must be 64 hex chars (32 bytes)")
	}
	b, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	a, err := cipher.NewGCM(b)
	if err != nil {
		return nil, err
	}
	return &Sealer{a}, nil
}

// Seal returns nonce||ciphertext. aad binds the value to its row (e.g. the
// organization id) so a ciphertext copied to another row fails to open.
func (s *Sealer) Seal(plain, aad []byte) []byte {
	nonce := make([]byte, s.aead.NonceSize())
	rand.Read(nonce)
	return s.aead.Seal(nonce, nonce, plain, aad)
}

func (s *Sealer) Open(sealed, aad []byte) ([]byte, error) {
	n := s.aead.NonceSize()
	if len(sealed) < n {
		return nil, errors.New("sealed value too short")
	}
	return s.aead.Open(nil, sealed[:n], sealed[n:], aad)
}
