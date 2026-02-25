package evenodd

import (
	requests "crypto-gambling-admin/internal"
	"crypto-gambling-admin/internal/urls"
	"crypto-gambling-admin/utils"
)

func ParseSetNextWinnerSideResponse(data string) (*SetNextWinnerOptionResponse, error) {
	var parsedData SetNextWinnerOptionResponse
	err := utils.ParseJSON([]byte(data), &parsedData)
	if err != nil {
		return nil, err
	}
	return &parsedData, nil
}

func SetNextWinnerOption(isMainnet bool, winnerOption EBetOption) (*SetNextWinnerOptionResponse, error) {
	body := SetNextWinnerOptionDTO{
		IsMainnet:    isMainnet,
		WinnerOption: winnerOption,
	}

	httpClient := requests.NewHttpClient()
	err, _, dataStr := httpClient.Post(urls.SetEONextWinnerOptionPath, body)

	if err != nil {
		return nil, err
	}

	parsedData, err := ParseSetNextWinnerSideResponse(dataStr)
	if err != nil {
		return nil, err
	}
	return parsedData, nil
}
