package dtos

import "github.com/google/uuid"

type Payment struct {
	PreferenceFiatType string         `json:"preference_fiat_type"`
	UpdatedAt          string         `json:"updatedAt"`
	CreatedAt          string         `json:"createdAt"`
	CryptoPockets      []CryptoPocket `json:"crypto_pockets"`
	ID                 uuid.UUID      `json:"id"`
	CreditID           uuid.UUID      `json:"credit_id"`
	UserID             uuid.UUID      `json:"user_id"`
}

type PaymentPaginate struct {
	Data         []Payment `json:"data"`
	CurrentPage  int       `json:"currentPage"`
	TotalPages   int       `json:"totalPages"`
	TotalRecords int       `json:"totalRecords"`
}
