package dtos

type Gather struct {
	TransactionID  Transaction  `json:"transaction_id"`
	CreatedAt      string       `json:"createdAt"`
	UpdatedAt      string       `json:"updatedAt"`
	ID             string       `json:"id"`
	CryptoPocketID CryptoPocket `json:"crypto_pocket_id"`
}

type GatherPaginate struct {
	Data         []Gather `json:"data"`
	CurrentPage  int      `json:"currentPage"`
	TotalPages   int      `json:"totalPages"`
	TotalRecords int      `json:"totalRecords"`
}
