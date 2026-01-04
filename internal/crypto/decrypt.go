package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"errors"
)

func DecryptData[T any](encryptedB64 string, key string) (T, error) {
	var zero T

	if encryptedB64 == "" {
		return zero, errors.New("empty encrypted data")
	}

	// 1️⃣ Base64 decode
	cipherText, err := base64.StdEncoding.DecodeString(encryptedB64)
	if err != nil {
		return zero, err
	}

	// 2️⃣ AES block
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return zero, err
	}

	if len(cipherText) < aes.BlockSize {
		return zero, errors.New("ciphertext too short")
	}

	// 3️⃣ IV (first 16 bytes)
	iv := cipherText[:aes.BlockSize]
	cipherText = cipherText[aes.BlockSize:]

	// 4️⃣ Decrypt (AES-CBC)
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(cipherText, cipherText)

	// 5️⃣ Remove padding
	plainText, err := pkcs7Unpad(cipherText)
	if err != nil {
		return zero, err
	}

	// 6️⃣ Decode JSON
	var result T
	if err := json.Unmarshal(plainText, &result); err != nil {
		return zero, err
	}

	return result, nil
}
