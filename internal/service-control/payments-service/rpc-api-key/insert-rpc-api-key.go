package rpcapikey

import (
	requests "crypto-gambling-admin/internal"
	"crypto-gambling-admin/internal/service-control/payments-service/dtos"
	"crypto-gambling-admin/internal/urls"
	"crypto-gambling-admin/utils"
	"fmt"
)

func parseRpcApiKeyResponse(data string) (*dtos.RpcApiKey, error) {
	var parsedData *dtos.RpcApiKey
	err := utils.ParseJSON([]byte(data), &parsedData)
	if err != nil {
		return nil, err
	}
	return parsedData, nil
}

type InsertRpcAPIKeyDTO struct {
	ProviderName     dtos.ERpcProviderName   `json:"provider_name"`
	NetworkDedicated dtos.ESupportEvmNetwork `json:"network_dedicated"`
	Protocol         dtos.EProtocol          `json:"protocol"`
	APIKey           string                  `json:"apiKey"`
	IsMainnet        bool                    `json:"is_mainnet"`
}

func InsertRpcAPIKey(
	provider_name dtos.ERpcProviderName,
	network_dedicated dtos.ESupportEvmNetwork,
	is_mainnet bool,
	protocol dtos.EProtocol,
	apiKey string,
) (*dtos.RpcApiKey, error) {
	url := urls.InsertRpcApiKeyMainnetPath

	httpClient := requests.NewHttpClient()

	body := InsertRpcAPIKeyDTO{
		ProviderName:     provider_name,
		NetworkDedicated: network_dedicated,
		IsMainnet:        is_mainnet,
		Protocol:         protocol,
		APIKey:           apiKey,
	}

	err, response, dataStr := httpClient.Post(url, body)

	if err != nil {
		return nil, err
	}

	if response.StatusCode != 201 {
		return nil, fmt.Errorf("Error message from server: %v", response.Message)
	}

	parsedData, err := parseRpcApiKeyResponse(dataStr)
	if err != nil {
		return nil, err
	}

	return parsedData, nil
}
