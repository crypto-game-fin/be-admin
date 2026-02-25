package rpcapikey

import (
	requests "crypto-gambling-admin/internal"
	"crypto-gambling-admin/internal/service-control/payments-service/dtos"
	"crypto-gambling-admin/internal/urls"
	"crypto-gambling-admin/utils"
	"fmt"
)

func parseRpcApiKeysResponse(data string) ([]dtos.RpcApiKey, error) {
	var parsedData []dtos.RpcApiKey
	err := utils.ParseJSON([]byte(data), &parsedData)
	if err != nil {
		return nil, err
	}
	return parsedData, nil
}

func GetRpcApiKeys() ([]dtos.RpcApiKey, error) {
	httpClient := requests.NewHttpClient()

	err, response, dataStr := httpClient.Get(urls.GetRpcApiKeyMainnetPath, nil)

	if err != nil {
		return nil, err
	}

	if response.StatusCode != 200 {
		return nil, fmt.Errorf("Error message from server: %v", response.Message)
	}

	parsedData, err := parseRpcApiKeysResponse(dataStr)
	if err != nil {
		return nil, err
	}

	return parsedData, nil
}
