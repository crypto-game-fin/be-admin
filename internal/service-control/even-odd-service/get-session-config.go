package evenodd

import (
	requests "crypto-gambling-admin/internal"
	"crypto-gambling-admin/internal/urls"
	"crypto-gambling-admin/utils"
	"fmt"
	"strconv"
)

func ParseGetSessionConfigResponse(data string) (*GetSessionConfigResponse, error) {
	var parsedData GetSessionConfigResponse
	err := utils.ParseJSON([]byte(data), &parsedData)
	if err != nil {
		return nil, err
	}
	return &parsedData, nil
}

func GetSessionConfig(isMainnet bool) (*GetSessionConfigResponse, error) {
	httpClient := requests.NewHttpClient()
	err, _, dataStr := httpClient.Get(urls.GetEOSessionConfigPath, map[string]string{"isMainnet": strconv.FormatBool(isMainnet)})

	if err != nil {
		fmt.Println("err 1", err)
		return nil, err
	}

	parsedData, err := ParseGetSessionConfigResponse(dataStr)
	if err != nil {
		fmt.Println("err 2", err)
		return nil, err
	}
	return parsedData, nil
}
