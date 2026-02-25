package underover

import (
	"encoding/json"
	"strconv"
)

// SetIsLessWinDTO ...
type SetIsLessWinDTO struct {
	BetPlayersToApply    *int `json:"betPlayersToApply,omitempty"`
	DiffUnderOverToApply *int `json:"diffUnderOverToApply,omitempty"`
	IsMainnet            bool `json:"isMainnet"`
	IsLessWin            bool `json:"isLessWin"`
}

type IntFromString int

func (i *IntFromString) UnmarshalJSON(data []byte) error {
	var temp string
	if err := json.Unmarshal(data, &temp); err != nil {
		return err
	}
	value, err := strconv.Atoi(temp)
	if err != nil {
		return err
	}
	*i = IntFromString(value)
	return nil
}

type IsLessWinResponseDTO struct {
	IsLessWin            IntFromString `json:"is_less_win"`
	PlayersToApply       IntFromString `json:"players_to_apply"`
	DiffUnderOverToApply IntFromString `json:"diff_under_over_to_apply"`
}

// SetNextWinnerSideDTO ...
type EBetSide string

const (
	Under EBetSide = "under"
	Over  EBetSide = "over"
)

type SetNextWinnerSideDTO struct {
	WinnerSide EBetSide `json:"winnerSide"`
	IsMainnet  bool     `json:"isMainnet"`
}

type SetNextWinnerSideResponseDTO struct{ NextWinnerSide EBetSide }

// GetSessionConfigResponseDTO ...
type GetSessionConfigResponseDTO struct {
	NextWinnerSide  EBetSide             `json:"nextWinnerSide"`
	IsLessWinConfig IsLessWinResponseDTO `json:"isLessWinConfig"`
}
