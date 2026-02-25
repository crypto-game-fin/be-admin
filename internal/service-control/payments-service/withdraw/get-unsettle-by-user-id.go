package withdraw

import (
	requests "crypto-gambling-admin/internal"
	"crypto-gambling-admin/internal/service-control/payments-service/dtos"
	"crypto-gambling-admin/internal/urls"
	"crypto-gambling-admin/utils"
)

func parseWithdrawArr(data string) ([]dtos.Withdraw, error) {
	var parsedData []dtos.Withdraw
	err := utils.ParseJSON([]byte(data), &parsedData)
	if err != nil {
		return nil, err
	}
	return parsedData, nil
}

func GetUnsettleByUserId(isMainnet bool, userId string) ([]dtos.Withdraw, error) {
	httpClient := requests.NewHttpClient()
	var url string
	if isMainnet {
		url = urls.GetUnSettleWithdrawByUSerIdMainnetPath
	} else {
		url = urls.GetUnSettleWithdrawByUSerIdTestnetPath
	}

	err, _, dataStr := httpClient.Get(url, map[string]string{"userId": userId})

	if err != nil {
		return nil, err
	}

	data, err := parseWithdrawArr(dataStr)

	if err != nil {
		return nil, err
	}

	return data, nil
}
