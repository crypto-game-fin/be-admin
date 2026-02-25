package dtos

type Tx struct {
	Network     string `json:"network"`
	TokenName   string `json:"tokenName"`
	SignatureTx string `json:"signatureTx"`
}

type InsertGathersDTO struct {
	PaymentID string `json:"paymentId"`
	Txs       []Tx   `json:"txs"`
}
