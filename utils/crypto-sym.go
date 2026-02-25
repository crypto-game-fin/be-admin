package utils

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"

	"golang.org/x/crypto/pbkdf2"
)

var (
	Salt             = os.Getenv("PROD_SALT")
	EncryptedSymPass = os.Getenv("PROD_ECRYPTED_SYMMETRIC_KEY")
	Iterations       = 100000
	Keylen           = 32
	Digest           = "sha256"
)

func getKey() ([]byte, error) {
	salt := []byte(Salt)
	password := []byte(EncryptedSymPass)

	key := pbkdf2.Key(password, salt, Iterations, Keylen, sha256.New)
	if len(key) != Keylen {
		return nil, errors.New("get key failed")
	}
	return key, nil
}

func addPKCS7Padding(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padText := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, padText...)
}

func removePKCS7Padding(data []byte) ([]byte, error) {
	length := len(data)
	if length == 0 {
		return nil, errors.New("invalid padding size")
	}
	padding := int(data[length-1])
	if padding > length {
		return nil, errors.New("invalid padding size")
	}
	return data[:length-padding], nil
}

func EncryptSym(data interface{}) (string, string, error) {
	key, err := getKey()
	if err != nil {
		return "", "", err
	}

	iv := make([]byte, aes.BlockSize)
	_, err = rand.Read(iv)
	if err != nil {
		return "", "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", "", err
	}

	plaintext := []byte(fmt.Sprintf("%v", data))
	plaintext = addPKCS7Padding(plaintext, aes.BlockSize)

	ciphertext := make([]byte, len(plaintext))
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext, plaintext)

	return hex.EncodeToString(ciphertext), hex.EncodeToString(iv), nil
}

func DecryptSym(encryptedData, ivString string) (interface{}, error) {
	key, err := getKey()
	if err != nil {
		return nil, err
	}

	ivBuffer, err := hex.DecodeString(ivString)
	if err != nil {
		return nil, errors.New("invalid IV format")
	}

	ciphertext, err := hex.DecodeString(encryptedData)
	if err != nil {
		return nil, errors.New("invalid encrypted data")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	if len(ciphertext)%aes.BlockSize != 0 {
		return nil, errors.New("ciphertext is not a multiple of the block size")
	}

	plaintext := make([]byte, len(ciphertext))
	mode := cipher.NewCBCDecrypter(block, ivBuffer)
	mode.CryptBlocks(plaintext, ciphertext)

	plaintext, err = removePKCS7Padding(plaintext)
	if err != nil {
		return nil, err
	}

	return string(plaintext), nil
}
