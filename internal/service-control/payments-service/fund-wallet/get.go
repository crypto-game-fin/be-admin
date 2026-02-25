package fundwallet

import (
	requests "crypto-gambling-admin/internal"
	"crypto-gambling-admin/internal/service-control/payments-service/dtos"
	"crypto-gambling-admin/internal/urls"
	"crypto-gambling-admin/utils"
	"fmt"
)

func GetAllFundWalletMainnet() ([]dtos.FundWallet, error) {
	httpClient := requests.NewHttpClient()

	err, res, dataStr := httpClient.Get(urls.GetAllFundWalletMainnetPath, nil)
	if err != nil {
		return nil, err
	}

	if res.StatusCode != 200 {
		return nil, fmt.Errorf("Failed to get all fund wallet mainnet, status code: %d", res.StatusCode)
	}

	parsedData, err := parseFundWallets(dataStr)
	if err != nil {
		return nil, err
	}

	return parsedData, nil
}

func GetFundWalletByIdMainnet(id string) (*dtos.FundWallet, error) {
	httpClient := requests.NewHttpClient()

	err, res, dataStr := httpClient.Get(urls.GetFundWalletByIdMainnetPath, map[string]string{"id": id})
	if err != nil {
		return nil, err
	}

	if res.StatusCode != 200 {
		return nil, fmt.Errorf("Failed to get fund wallet by id mainnet, status code: %d", res.StatusCode)
	}

	parsedData, err := parseFundWallet(dataStr)
	if err != nil {
		return nil, err
	}

	return parsedData, nil
}

func IsFundSufficient(isMainnet bool, fiatType TSupportFiatCurrencies, amountFiat string, tokenName TSupportedToken, network TSupportNetwork) (bool, error) {
	httpClient := requests.NewHttpClient()
	var url string
	if isMainnet {
		url = urls.IsSufficientFundMainnetPath
	} else {
		url = urls.IsSufficientFundTestnetPath
	}

	err, res, dataStr := httpClient.Get(url, map[string]string{
		"fiatType":   string(fiatType),
		"amountFiat": amountFiat,
		"tokenName":  string(tokenName),
		"network":    string(network),
	})

	if err != nil {
		return false, err
	}

	if res.StatusCode != 200 {
		return false, fmt.Errorf("Failed to check sufficient fund mainnet, status code: %d", res.StatusCode)
	}

	var parsedData bool
	err = utils.ParseJSON([]byte(dataStr), &parsedData)
	if err != nil {
		return false, err
	}

	return parsedData, nil
}
