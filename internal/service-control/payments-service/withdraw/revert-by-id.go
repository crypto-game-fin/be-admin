package withdraw

import (
	requests "crypto-gambling-admin/internal"
	"crypto-gambling-admin/internal/urls"
	"fmt"
)

func RevertWithdrawById(isMainnet bool, withdrawId string) (*bool, error) {
	var url string
	if isMainnet {
		url = urls.RevertWithdrawByIdMainnetPath
	} else {
		url = urls.RevertWithdrawByIdTestnetPath
	}

	httpClient := requests.NewHttpClient()

	err, response, dataStr := httpClient.Post(url, map[string]string{"withdrawId": withdrawId})
	if err != nil {
		return nil, err
	}

	if response.StatusCode != 200 {
		return nil, fmt.Errorf("Error message from server: %v", response.Message)
	}

	var isReverted bool
	if dataStr == "true" {
		isReverted = true
	} else {
		isReverted = false
	}

	return &isReverted, nil
}
