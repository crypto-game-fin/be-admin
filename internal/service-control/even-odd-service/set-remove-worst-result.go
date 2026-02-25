package evenodd

import (
	requests "crypto-gambling-admin/internal"
	"crypto-gambling-admin/internal/urls"
	"crypto-gambling-admin/utils"
)

func ParseSetRemoveWorstResultsResponse(data string) (*SetRemoveWorstResultsResponse, error) {
	var parsedData SetRemoveWorstResultsResponse
	err := utils.ParseJSON([]byte(data), &parsedData)
	if err != nil {
		return nil, err
	}
	return &parsedData, nil
}

func SetRemoveWorstResults(isMainnet bool, numberOfWorstResultsToRemove int) (*SetRemoveWorstResultsResponse, error) {
	body := SetRemoveWorstResultsDTO{
		IsMainnet:                    isMainnet,
		NumberOfWorstResultsToRemove: numberOfWorstResultsToRemove,
	}

	httpClient := requests.NewHttpClient()
	err, _, dataStr := httpClient.Post(urls.SetEORemoveWorstResults, body)

	if err != nil {
		return nil, err
	}

	parsedData, err := ParseSetRemoveWorstResultsResponse(dataStr)
	if err != nil {
		return nil, err
	}
	return parsedData, nil
}
