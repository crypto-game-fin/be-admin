package rpckeys

import (
	"crypto-gambling-admin/internal/service-control/payments-service/dtos"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
)

var DEFAULT_PROVIDER_NAME = dtos.Infura

type APIKeyDTO struct {
	Provider_name     dtos.ERpcProviderName
	Network_dedicated dtos.ESupportEvmNetwork
	Protocol          dtos.EProtocol
	ApiKey            string
	Is_mainnet        bool
}

type APIKeysHolder struct {
	APIKeys []string `json:"apiKeys"`
}

func GenerateInfuraKeys() []APIKeyDTO {
	data, err := os.ReadFile(filepath.Join("rpc-keys", "json-keys", "infura.json"))
	if err != nil {
		log.Fatalf("Không thể đọc file: %v", err)
	}

	var config APIKeysHolder
	if err := json.Unmarshal(data, &config); err != nil {
		log.Fatalf("Không thể parse JSON: %v", err)
	}

	apiKeys := config.APIKeys

	networks := []dtos.ESupportEvmNetwork{dtos.ETH, dtos.BNB, dtos.POL}
	var insertRpcApiKeyDTOs []APIKeyDTO

	for _, network := range networks {
		if len(apiKeys) > 0 {
			mainnetKey := apiKeys[len(apiKeys)-1]
			apiKeys = apiKeys[:len(apiKeys)-1]
			insertRpcApiKeyDTOs = append(insertRpcApiKeyDTOs, APIKeyDTO{
				Provider_name:     DEFAULT_PROVIDER_NAME,
				Network_dedicated: network,
				Is_mainnet:        true,
				Protocol:          dtos.HTTPS,
				ApiKey:            mainnetKey,
			})
		}

		if len(apiKeys) > 0 {
			testnetKey := apiKeys[len(apiKeys)-1]
			apiKeys = apiKeys[:len(apiKeys)-1]
			insertRpcApiKeyDTOs = append(insertRpcApiKeyDTOs, APIKeyDTO{
				Provider_name:     DEFAULT_PROVIDER_NAME,
				Network_dedicated: network,
				Is_mainnet:        false,
				Protocol:          dtos.HTTPS,
				ApiKey:            testnetKey,
			})
		}
	}

	for len(apiKeys) > 0 {
		for _, network := range networks {
			if len(apiKeys) > 0 {
				wssMainnetKey := apiKeys[len(apiKeys)-1]
				apiKeys = apiKeys[:len(apiKeys)-1]
				insertRpcApiKeyDTOs = append(insertRpcApiKeyDTOs, APIKeyDTO{
					Provider_name:     DEFAULT_PROVIDER_NAME,
					Network_dedicated: network,
					Is_mainnet:        true,
					Protocol:          dtos.WSS,
					ApiKey:            wssMainnetKey,
				})
			}

			if network == "bnb" {
				continue
			}

			if len(apiKeys) > 0 {
				wssTestnetKey := apiKeys[len(apiKeys)-1]
				apiKeys = apiKeys[:len(apiKeys)-1]
				insertRpcApiKeyDTOs = append(insertRpcApiKeyDTOs, APIKeyDTO{
					Provider_name:     DEFAULT_PROVIDER_NAME,
					Network_dedicated: network,
					Is_mainnet:        false,
					Protocol:          dtos.WSS,
					ApiKey:            wssTestnetKey,
				})
			}
		}
	}
	return insertRpcApiKeyDTOs
}
