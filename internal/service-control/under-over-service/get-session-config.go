package underover

import (
	requests "crypto-gambling-admin/internal"
	"crypto-gambling-admin/internal/urls"
	"crypto-gambling-admin/utils"
	"fmt"
	"strconv"
)

func ParseGetSessionConfigResponse(data string) (*GetSessionConfigResponseDTO, error) {
	var parsedData GetSessionConfigResponseDTO
	err := utils.ParseJSON([]byte(data), &parsedData)
	if err != nil {
		return nil, err
	}
	return &parsedData, nil
}

func GetSessionConfig(isMainnet bool) (*GetSessionConfigResponseDTO, error) {
	httpClient := requests.NewHttpClient()
	err, _, dataStr := httpClient.Get(urls.GetUOSessionConfigPath, map[string]string{"isMainnet": strconv.FormatBool(isMainnet)})

	if err != nil {
		fmt.Println("error1: ", err)
		return nil, err
	}

	parsedData, err := ParseGetSessionConfigResponse(dataStr)
	if err != nil {
		fmt.Println("error2: ", err)
		return nil, err
	}
	return parsedData, nil
}
