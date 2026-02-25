package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CryptoPocket struct {
	gorm.Model
	ID            uuid.UUID `gorm:"type:uuid;unique;not null" json:"id"`
	PaymentID     uuid.UUID `gorm:"type:uuid;not null" json:"payment_id"`                  // Khóa ngoại liên kết với Payment
	Payment       Payment   `gorm:"foreignKey:PaymentID" json:"payment"`                   // Mối quan hệ với Payment
	TokenName     string    `gorm:"type:varchar(255);not null" json:"token_name"`          // Tên token (ví dụ: ETH, BTC, ...)
	Network       string    `gorm:"type:varchar(255);not null" json:"network"`             // Mạng hỗ trợ (ví dụ: ethereum, binance, ... )
	CryptedWallet string    `gorm:"type:varchar(511);not null" json:"crypted_wallet"`      // Ví ví được mã hóa
	AddressWallet string    `gorm:"type:varchar(511);not null" json:"address_wallet"`      // Địa chỉ ví
	IsMainnet     bool      `gorm:"type:boolean;default:false;not null" json:"is_mainnet"` // Ví dụ: Trạng thái mạng (mainnet hay không)
	Balance       string    `gorm:"type:varchar(255);not null" json:"balance"`             // Số dư
}
