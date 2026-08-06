package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
)

var ErrAIEncryptionUnavailable = errors.New("AI_CONFIG_ENCRYPTION_KEY 未配置或无效")

const aiKeyEnvelopeVersion byte = 1

type AIKeyCipher struct {
	key []byte
	err error
}

func NewAIKeyCipher(encoded string) *AIKeyCipher {
	encoded = strings.TrimSpace(encoded)
	if encoded == "" {
		return &AIKeyCipher{err: ErrAIEncryptionUnavailable}
	}
	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		key, err = base64.RawStdEncoding.DecodeString(encoded)
	}
	if err != nil || len(key) != 32 {
		return &AIKeyCipher{err: ErrAIEncryptionUnavailable}
	}
	return &AIKeyCipher{key: key}
}

func (c *AIKeyCipher) Available() bool { return c != nil && c.err == nil && len(c.key) == 32 }

func (c *AIKeyCipher) Error() error {
	if c == nil || c.err != nil {
		return ErrAIEncryptionUnavailable
	}
	return nil
}

func (c *AIKeyCipher) Encrypt(plaintext string) ([]byte, error) {
	if !c.Available() {
		return nil, ErrAIEncryptionUnavailable
	}
	block, err := aes.NewCipher(c.key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	result := make([]byte, 1, 1+len(nonce)+len(plaintext)+gcm.Overhead())
	result[0] = aiKeyEnvelopeVersion
	result = append(result, nonce...)
	result = gcm.Seal(result, nonce, []byte(plaintext), []byte("fundanalysis:ai-provider-key:v1"))
	return result, nil
}

func (c *AIKeyCipher) Decrypt(envelope []byte) (string, error) {
	if !c.Available() {
		return "", ErrAIEncryptionUnavailable
	}
	block, err := aes.NewCipher(c.key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(envelope) < 1+gcm.NonceSize()+gcm.Overhead() || envelope[0] != aiKeyEnvelopeVersion {
		return "", fmt.Errorf("invalid encrypted AI key envelope")
	}
	nonce := envelope[1 : 1+gcm.NonceSize()]
	plaintext, err := gcm.Open(nil, nonce, envelope[1+gcm.NonceSize():], []byte("fundanalysis:ai-provider-key:v1"))
	if err != nil {
		return "", fmt.Errorf("decrypt AI key: %w", err)
	}
	return string(plaintext), nil
}
