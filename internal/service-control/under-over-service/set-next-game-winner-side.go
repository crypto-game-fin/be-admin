package underover

import (
	requests "crypto-gambling-admin/internal"
	"crypto-gambling-admin/internal/urls"
	"crypto-gambling-admin/utils"
)

func ParseSetNextWinnerSideResponse(data string) (*SetNextWinnerSideResponseDTO, error) {
	var parsedData SetNextWinnerSideResponseDTO
	err := utils.ParseJSON([]byte(data), &parsedData)
	if err != nil {
		return nil, err
	}
	return &parsedData, nil
}

func SetNextWinnerSide(isMainnet bool, winnerSide EBetSide) (*SetNextWinnerSideResponseDTO, error) {
	body := SetNextWinnerSideDTO{
		IsMainnet:  isMainnet,
		WinnerSide: winnerSide,
	}

	httpClient := requests.NewHttpClient()
	err, _, dataStr := httpClient.Post(urls.SetUONextSessionWinnerSidePath, body)

	if err != nil {
		return nil, err
	}

	parsedData, err := ParseSetNextWinnerSideResponse(dataStr)
	if err != nil {
		return nil, err
	}
	return parsedData, nil
}
