package utils

import (
	"crypto-gambling-admin/internal/gorm/models"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

func ParseJSON(data []byte, v interface{}) error {
	err := json.Unmarshal(data, v)
	if err != nil {
		log.Printf("Error unmarshalling JSON: %v", err)
		return err
	}
	return nil
}

func ParseString(data interface{}) (error, string) {
	if data == nil {
		return nil, ""
	}
	dataJSON, err := json.Marshal(data)
	if err != nil {
		return err, ""
	}
	return nil, string(dataJSON)
}

func PrintStruct(v interface{}) {
	// Chuyển struct thành JSON với thụt dòng (indent)
	prettyJSON, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		log.Printf("Error marshalling struct: %v", err)
		return
	}
	fmt.Println(string(prettyJSON))
}

func IsIdExist(ids []uuid.UUID, id uuid.UUID) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

func GetRootDir() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		if _, err := os.Stat(filepath.Join(cwd, "go.mod")); err == nil {
			return cwd, nil
		}
		cwd = filepath.Dir(cwd)
		if cwd == "/" {
			return "", fmt.Errorf("project root directory not found")
		}
	}
}

func HexStringToBytes(hexStr string) ([]byte, error) {
	var bytes []byte
	for i := 0; i < len(hexStr); i += 2 {
		hexByte := hexStr[i : i+2]
		var byteValue byte
		_, err := fmt.Sscanf(hexByte, "%x", &byteValue)
		if err != nil {
			return nil, err
		}
		bytes = append(bytes, byteValue)
	}
	return bytes, nil
}

func FilterPocket(pockets []models.CryptoPocket, isMainnet bool) []models.CryptoPocket {
	var result []models.CryptoPocket
	for _, pocket := range pockets {
		if pocket.IsMainnet == isMainnet {
			result = append(result, pocket)
		}
	}
	return result
}

func MulBigIntFloatInAccurate(bigInt *big.Int, floatVal float64) *big.Int {
	floatBig := new(big.Float).SetPrec(2048).SetFloat64(floatVal)

	bigIntFloat := new(big.Float).SetPrec(2048).SetInt(bigInt)

	fresult := new(big.Float)
	fresult.Mul(bigIntFloat, floatBig)

	fresult = fresult.SetMode(big.ToZero)

	iresult := new(big.Int)
	fresult.Int(iresult)

	return iresult
}
