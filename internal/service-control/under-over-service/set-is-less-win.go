package underover

import (
	requests "crypto-gambling-admin/internal"
	"crypto-gambling-admin/internal/urls"
	"crypto-gambling-admin/utils"
)

func ParseSetIsLessWinResponse(data string) (*IsLessWinResponseDTO, error) {
	var parsedData IsLessWinResponseDTO
	err := utils.ParseJSON([]byte(data), &parsedData)
	if err != nil {
		return nil, err
	}
	return &parsedData, nil
}

func SetIsLessWin(isMainnet bool, isLessWin bool, betPlayersToApply int, diffUnderOverToApply int) (*IsLessWinResponseDTO, error) {
	body := SetIsLessWinDTO{
		IsMainnet:            isMainnet,
		IsLessWin:            isLessWin,
		BetPlayersToApply:    &betPlayersToApply,
		DiffUnderOverToApply: &diffUnderOverToApply,
	}

	httpClient := requests.NewHttpClient()
	err, _, dataStr := httpClient.Post(urls.SetUOIsLessWinPath, body)

	if err != nil {
		return nil, err
	}

	parsedData, err := ParseSetIsLessWinResponse(dataStr)
	if err != nil {
		return nil, err
	}
	return parsedData, nil
}
