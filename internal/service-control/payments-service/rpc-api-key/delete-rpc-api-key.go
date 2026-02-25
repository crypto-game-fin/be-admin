package rpcapikey

import (
	requests "crypto-gambling-admin/internal"
	"crypto-gambling-admin/internal/service-control/payments-service/dtos"
	"crypto-gambling-admin/internal/urls"
	"fmt"
)

func DeleteRpcApiKeyById(rpcApiKeyId string) (*dtos.RpcApiKey, error) {
	url := urls.DeleteRpcApiKeyMainnetPath

	httpClient := requests.NewHttpClient()

	err, response, dataStr := httpClient.Post(url, map[string]string{"id": rpcApiKeyId})

	if err != nil {
		return nil, err
	}

	if response.StatusCode != 200 {
		return nil, fmt.Errorf("Error message from server: %v", response.Message)
	}

	parsedData, err := parseRpcApiKeyResponse(dataStr)
	if err != nil {
		return nil, err
	}

	return parsedData, nil
}
