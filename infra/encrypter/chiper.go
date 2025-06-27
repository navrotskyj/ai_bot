package encrypter

import (
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
)

type DataEncrypter struct {
	gcm cipher.AEAD
}

func New(key []byte) (*DataEncrypter, error) {
	sh := crypto.SHA3_256.New()
	sh.Write(key)
	hash := sh.Sum(nil)

	block, err := aes.NewCipher(hash[:32])
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	return &DataEncrypter{
		gcm: gcm,
	}, nil
}

// encrypt шифрує дані за допомогою AES-GCM.
func (de *DataEncrypter) Encrypt(plaintext []byte) ([]byte, error) {
	nonce := make([]byte, de.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	return de.gcm.Seal(nonce, nonce, plaintext, nil), nil
}

// decrypt дешифрує дані, зашифровані за допомогою AES-GCM.
func (de *DataEncrypter) Decrypt(text []byte) ([]byte, error) {
	nonceSize := de.gcm.NonceSize()
	if len(text) < nonceSize {
		return nil, fmt.Errorf("error")
	}

	nonce, ciphertext := text[:nonceSize], text[nonceSize:]
	plaintext, err := de.gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}
