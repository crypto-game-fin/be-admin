package withdraw

import (
	requests "crypto-gambling-admin/internal"
	"crypto-gambling-admin/internal/service-control/payments-service/dtos"
	"crypto-gambling-admin/internal/urls"
	"crypto-gambling-admin/utils"
	"fmt"
)

func parseWithdraw(data string) (*dtos.Withdraw, error) {
	var parsedData *dtos.Withdraw
	err := utils.ParseJSON([]byte(data), &parsedData)
	if err != nil {
		return nil, err
	}
	return parsedData, nil
}

func SettleWithdrawById(isMainnet bool, withdrawId string) (*dtos.Withdraw, error) {
	var url string
	if isMainnet {
		url = urls.SettleWithdrawByIdMainnetPath
	} else {
		url = urls.SettleWithdrawByIdTestnetPath
	}

	httpClient := requests.NewHttpClient()

	err, response, dataStr := httpClient.Post(url, map[string]string{"withdrawId": withdrawId})
	if err != nil {
		fmt.Printf("Err1 %v\n", err)
		return nil, err
	}

	if response.StatusCode != 200 {
		return nil, fmt.Errorf("Error message from server: %v", response.Message)
	}

	data, err := parseWithdraw(dataStr)
	if err != nil {
		fmt.Printf("Err2 %v\n", err)
		return nil, err
	}

	return data, nil
}
