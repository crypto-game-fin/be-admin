package rpcapikey

import (
	requests "crypto-gambling-admin/internal"
	"crypto-gambling-admin/internal/service-control/payments-service/dtos"
	"crypto-gambling-admin/internal/urls"
	"fmt"
)

type TPaymentService string

const (
	PaymentMainnet            TPaymentService = "payment-mainnet"
	PaymentTestnet            TPaymentService = "payment-testnet"
	PaymentMainnetAutoDeposit TPaymentService = "payment-mainnet-auto-deposit"
	PaymentTestnetAutoDeposit TPaymentService = "payment-testnet-auto-deposit"
)

func IsBlockchainLive(paymentService TPaymentService, network dtos.ESupportEvmNetwork, protocol dtos.EProtocol) (*bool, error) {
	var url string
	switch paymentService {
	case PaymentMainnet:
		url = urls.CheckBlockChainMainnetPath
	case PaymentTestnet:
		url = urls.CheckBlockChainTestnetPath
	case PaymentMainnetAutoDeposit:
		url = urls.CheckBlockChainAutoDepositMainnetPath
	case PaymentTestnetAutoDeposit:
		url = urls.CheckBlockChainAutoDepositTestnetPath
	}

	httpClient := requests.NewHttpClient()

	err, response, dataStr := httpClient.Get(url, map[string]string{"network": (string(network)), "protocol": string(protocol)})
	if err != nil {
		return nil, err
	}

	if response.StatusCode != 200 {
		return nil, fmt.Errorf("Error message from server: %v", response.Message)
	}

	var isLive bool
	if dataStr == "true" {
		isLive = true
	} else {
		isLive = false
	}

	return &isLive, nil
}
