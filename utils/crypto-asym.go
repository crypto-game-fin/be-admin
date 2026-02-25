package utils

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

var (
	BaseKeyDir                = "crypto-key"
	AsymKeyFolder      string = ""
	PrivateKeyFileName        = "private-key.pem"
	PublicKeyFileName         = "public-key.pem"
)

func generateKeyPair() (*rsa.PrivateKey, *rsa.PublicKey, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, nil, err
	}
	publicKey := &privateKey.PublicKey
	return privateKey, publicKey, nil
}

func saveKeyToFile(privateKey *rsa.PrivateKey, publicKey *rsa.PublicKey) error {
	currentDateTime := time.Now().Format("2006-01-02_15-04-05") // YYYY-MM-DD_HH-MM-SS

	dateDir := filepath.Join(BaseKeyDir, currentDateTime) // crypto-key/YYYY-MM-DD_HH-MM-SS

	// Tạo thư mục nếu chưa tồn tại
	err := os.MkdirAll(dateDir, os.ModePerm)
	if err != nil {
		return fmt.Errorf("Error creating directory: %v", err)
	}

	// Lưu private key
	privateFileName := filepath.Join(dateDir, PrivateKeyFileName)
	privateFile, err := os.Create(privateFileName)
	if err != nil {
		return fmt.Errorf("Error creating privateFile %v", err)
	}
	defer privateFile.Close()

	marshalPrivKey, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return fmt.Errorf("Error marshalling private key: %v", err)
	}
	privatePEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: marshalPrivKey,
	})
	_, err = privateFile.Write(privatePEM)
	if err != nil {
		return fmt.Errorf("Error writing privateFile %v", err)
	}

	// Lưu public key
	publicFileName := filepath.Join(dateDir, PublicKeyFileName)
	publicFile, err := os.Create(publicFileName)
	if err != nil {
		return fmt.Errorf("Error creating public key file: %v", err)
	}
	defer publicFile.Close()

	marshalPubKey, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		return fmt.Errorf("Error marshalling public key: %v", err)
	}
	publicPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: marshalPubKey,
	})
	_, err = publicFile.Write(publicPEM)
	if err != nil {
		return fmt.Errorf("Error writing public key to file: %v", err)
	}

	return nil
}

func CreateKeyPair() {
	privateKey, publicKey, err := generateKeyPair()
	if err != nil {
		fmt.Println("Error generating keys:", err)
		return
	}
	err = saveKeyToFile(privateKey, publicKey)
	if err != nil {
		fmt.Println("Error saving keys:", err)
		return
	}
	fmt.Println("Private and Public keys have been saved.")
}

func getPrivateKey() (*rsa.PrivateKey, error) {
	rootDir, err := GetRootDir()
	if err != nil {
		return nil, err
	}

	privateKeyPath := filepath.Join(rootDir, BaseKeyDir, AsymKeyFolder, PrivateKeyFileName)

	privBytes, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(privBytes)
	if block == nil {
		return nil, fmt.Errorf("failed to parse PEM block containing the key")
	}

	privParsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	privKey, ok := privParsed.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("failed to parse private key")
	}

	return privKey, nil
}

func getPublicKey() (*rsa.PublicKey, error) {
	rootDir, err := GetRootDir()
	if err != nil {
		return nil, err
	}

	pubBytes, err := os.ReadFile(filepath.Join(rootDir, BaseKeyDir, AsymKeyFolder, PublicKeyFileName))
	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(pubBytes)
	if block == nil {
		return nil, fmt.Errorf("failed to parse PEM block containing the key")
	}

	pubParsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	pubKey, ok := pubParsed.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("failed to parse public key")
	}

	return pubKey, nil
}

func EncryptByPublicKey(data interface{}) (string, error) {
	dataBytes, err := json.Marshal(data)
	if err != nil {
		return "", err
	}

	publicKey, err := getPublicKey()
	if err != nil {
		return "", err
	}

	encryptedData, err := rsa.EncryptOAEP(sha1.New(), rand.Reader, publicKey, dataBytes, nil)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", encryptedData), nil
}

func DecryptByPrivateKey(encryptedData string) (interface{}, error) {
	encryptedBytes, err := base64.StdEncoding.DecodeString(encryptedData)
	if err != nil {
		return nil, err
	}

	privateKey, err := getPrivateKey()
	if err != nil {
		return nil, err
	}

	decryptedData, err := rsa.DecryptOAEP(sha1.New(), rand.Reader, privateKey, encryptedBytes, nil)
	if err != nil {
		fmt.Println("Error decrypting data:", err)
		return nil, err
	}

	var originalData interface{}
	err = json.Unmarshal(decryptedData, &originalData)
	if err != nil {
		return nil, err
	}

	return originalData, nil
}
