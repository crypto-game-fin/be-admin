package dtos

import (
	"encoding/json"
	"errors"
)

type BoolFromString bool

func (b *BoolFromString) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	switch s {
	case "1":
		*b = true
	case "0":
		*b = false
	default:
		return errors.New("invalid value for BoolFromString")
	}

	return nil
}

type Transaction struct {
	GatherID    *string        `json:"gather_id"`
	DepositID   *string        `json:"deposit_id"`
	WithdrawID  *string        `json:"withdraw_id"`
	TxSignature string         `json:"tx_signature"`
	Network     string         `json:"network"`
	TokenName   string         `json:"token_name"`
	ID          string         `json:"id"`
	Amount      string         `json:"amount"`
	TxFee       string         `json:"tx_fee"`
	FromAddress string         `json:"from_address"`
	ToAddress   string         `json:"to_address"`
	CreatedAt   string         `json:"createdAt"`
	UpdatedAt   string         `json:"updatedAt"`
	Status      BoolFromString `json:"status"`
}
