// InsertFundWalletMainnetPath Promise<SuccessResponseDto<FundWallet>>
// DeleteFundWalletMainnetPath Promise<SuccessResponseDto<boolean>>

package fundwallet

import (
	requests "crypto-gambling-admin/internal"
	"crypto-gambling-admin/internal/service-control/payments-service/dtos"
	"crypto-gambling-admin/internal/urls"
	"crypto-gambling-admin/utils"
	"fmt"
)

type InsertFundWalletRequestDTO struct {
	TokenName      TSupportedToken `json:"tokenName"`
	Network        TSupportNetwork `json:"network"`
	EncrypedWallet string          `json:"encrypedWallet"`
	Iv             string          `json:"iv"`
	IsMainnet      bool            `json:"isMainnet"`
}

type FundWalletJson struct {
	PrivateKey string `json:"privateKey"`
	Address    string `json:"address"`
}

func InsertFundWallet(isMainnet bool, tokenName TSupportedToken, network TSupportNetwork, wallet *FundWalletJson) (*dtos.FundWallet, error) {
	httpClient := requests.NewHttpClient()

	err, jsonWallet := utils.ParseString(wallet)

	if err != nil {
		return nil, err
	}

	encryptedData, iv, err := utils.EncryptSym(jsonWallet)
	if err != nil {
		return nil, err
	}

	body := InsertFundWalletRequestDTO{
		TokenName:      tokenName,
		Network:        network,
		EncrypedWallet: encryptedData,
		Iv:             iv,
		IsMainnet:      isMainnet,
	}

	err, res, dataStr := httpClient.Post(urls.InsertFundWalletMainnetPath, body)
	if err != nil {
		return nil, err
	}

	if res.StatusCode != 201 {
		return nil, fmt.Errorf("Failed to insert fund wallet, status code: %d", res.StatusCode)
	}

	parsedData, err := parseFundWallet(dataStr)
	if err != nil {
		return nil, err
	}

	return parsedData, nil
}

func DeleteFundWallet(id string) (bool, error) {
	httpClient := requests.NewHttpClient()

	err, res, dataStr := httpClient.Post(urls.DeleteFundWalletMainnetPath, map[string]string{"id": id})
	if err != nil {
		return false, err
	}

	if res.StatusCode != 200 {
		return false, fmt.Errorf("Failed to delete fund wallet, status code: %d", res.StatusCode)
	}

	var parsedData bool
	err = utils.ParseJSON([]byte(dataStr), &parsedData)
	if err != nil {
		return false, err
	}

	return parsedData, nil
}
