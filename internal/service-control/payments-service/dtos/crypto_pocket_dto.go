package dtos

import "github.com/google/uuid"

type CryptoPocket struct {
	AddressWallet string    `json:"address_wallet"`
	Balance       string    `json:"balance"`
	CreatedAt     string    `json:"createdAt"`
	CryptedWallet string    `json:"crypted_wallet"`
	Network       string    `json:"network"`
	TokenName     string    `json:"token_name"`
	UpdatedAt     string    `json:"updatedAt"`
	ID            uuid.UUID `json:"id"`
	IsMainnet     bool      `json:"is_mainnet"`
}
