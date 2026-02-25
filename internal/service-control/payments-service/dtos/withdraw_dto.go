package dtos

type Withdraw struct {
	TransactionID    *Transaction `json:"transaction_id"`
	PaymentID        *Payment     `json:"payment_id"`
	CreditReceiptID  string       `json:"credit_receipt_id"`
	CryptoPrice      string       `json:"crypto_price"`
	ID               string       `json:"id"`
	Network          string       `json:"network"`
	ReceiverAddress  string       `json:"receiver_address"`
	TokenName        string       `json:"token_name"`
	CreatedAt        string       `json:"createdAt"`
	TxHash           string       `json:"tx_hash"`
	UpdatedAt        string       `json:"updatedAt"`
	WithdrawFeeInGas string       `json:"withdraw_fee_in_gas"`
	IsMainnet        bool         `json:"is_mainnet"`
}
