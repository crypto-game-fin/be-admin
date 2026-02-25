package dtos

type FundWallet struct {
	Id            string `json:"id"`
	EncryptedData string `json:"encrypted_data"`
	Iv            string `json:"iv"`
	Address       string `json:"address"`
	Network       string `json:"network"`
	TokenName     string `json:"token_name"`
	Balance       string `json:"balance"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
	IsMainnet     bool   `json:"is_mainnet"`
}
