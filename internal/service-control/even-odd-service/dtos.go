package evenodd

import (
	"fmt"
	"strconv"
)

// set next winner option
type EBetOption string

const (
	Even EBetOption = "even"
	Odd  EBetOption = "odd"
)

type SetNextWinnerOptionDTO struct {
	WinnerOption EBetOption `json:"winnerOption" binding:"required"`
	IsMainnet    bool       `json:"isMainnet" binding:"required"`
}

type SetNextWinnerOptionResponse struct {
	NextWinnerOption EBetOption `json:"nextWinnerOption"`
}

// set remove worst results
type SetRemoveWorstResultsDTO struct {
	IsMainnet                    bool `json:"isMainnet" binding:"required"`
	NumberOfWorstResultsToRemove int  `json:"numberOfWorstResultsToRemove" binding:"required"`
}

type IntFromString int

func (i *IntFromString) UnmarshalJSON(data []byte) error {
	strData := string(data)
	if len(strData) > 0 && strData[0] == '"' && strData[len(strData)-1] == '"' {
		strData = strData[1 : len(strData)-1]
	}

	parsedInt, err := strconv.Atoi(strData)
	if err != nil {
		return fmt.Errorf("failed to parse '%s' as int: %v", strData, err)
	}

	*i = IntFromString(parsedInt)
	return nil
}

type SetRemoveWorstResultsResponse struct {
	NumberOfWorstResultWillBeRemove IntFromString `json:"numberOfWorstResultWillBeRemove"`
}

// get session config
type GetSessionConfigResponse struct {
	NextWinnerOption                EBetOption    `json:"nextWinnerOption"`
	NumberOfWorstResultWillBeRemove IntFromString `json:"numberOfWorstResultWillBeRemove"`
}
