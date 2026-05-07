package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
)

const keySize = 32 // AES-256

// generateKey gera uma chave aleatória de 32 bytes (AES-256).
func generateKey() ([]byte, error) {
	key := make([]byte, keySize)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, fmt.Errorf("erro ao gerar chave: %w", err)
	}
	return key, nil
}

// aesEncrypt criptografa dados usando AES-256-GCM.
// Retorna: nonce (12 bytes) + ciphertext + tag (16 bytes).
func aesEncrypt(plaintext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	// Seal prepends the nonce to the ciphertext+tag
	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

// aesDecrypt descriptografa dados criptografados com aesEncrypt.
// Espera formato: nonce (12B) + ciphertext + tag (16B).
func aesDecrypt(ciphertext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	ns := gcm.NonceSize()
	if len(ciphertext) < ns {
		return nil, fmt.Errorf("dados muito curtos")
	}
	return gcm.Open(nil, ciphertext[:ns], ciphertext[ns:], nil)
}

// encryptFilename criptografa o nome do arquivo e retorna hex-encoded.
// A mesma chave criptografa tanto o nome quanto o conteúdo.
func encryptFilename(name string, key []byte) (string, error) {
	enc, err := aesEncrypt([]byte(name), key)
	if err != nil {
		return "", err
	}
	h := hex.EncodeToString(enc)
	if len(h) > 250 {
		return "", fmt.Errorf("nome muito longo após criptografia (%d chars). Use um nome menor que ~97 caracteres", len(h))
	}
	return h, nil
}

// decryptFilename decodifica hex e descriptografa para obter o nome original.
func decryptFilename(hexName string, key []byte) (string, error) {
	data, err := hex.DecodeString(hexName)
	if err != nil {
		return "", fmt.Errorf("hex inválido: %w", err)
	}
	dec, err := aesDecrypt(data, key)
	if err != nil {
		return "", err
	}
	return string(dec), nil
}

// hexEncode converte bytes para string hex.
func hexEncode(data []byte) string {
	return hex.EncodeToString(data)
}

// hexDecodeStr converte string hex para bytes.
func hexDecodeStr(s string) ([]byte, error) {
	return hex.DecodeString(s)
}
