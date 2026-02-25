package fundwallet

import (
	"crypto-gambling-admin/internal/service-control/payments-service/dtos"
	"crypto-gambling-admin/utils"
)

func parseFundWallet(data string) (*dtos.FundWallet, error) {
	var parsedData *dtos.FundWallet
	err := utils.ParseJSON([]byte(data), &parsedData)
	if err != nil {
		return nil, err
	}
	return parsedData, nil
}

func parseFundWallets(data string) ([]dtos.FundWallet, error) {
	var parsedData []dtos.FundWallet
	err := utils.ParseJSON([]byte(data), &parsedData)
	if err != nil {
		return nil, err
	}
	return parsedData, nil
}
