package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Payment struct {
	gorm.Model
	ID                 uuid.UUID      `gorm:"type:uuid;unique;not null" json:"id"`
	UserID             uuid.UUID      `gorm:"type:uuid;unique;not null" json:"user_id"`
	CreditID           uuid.UUID      `gorm:"type:uuid;unique;not null" json:"credit_id"`
	CryptoPockets      []CryptoPocket `gorm:"foreignKey:PaymentID" json:"crypto_pockets"`
	PreferenceFiatType string         `gorm:"type:varchar(255);default:'usd';not null" json:"preference_fiat_type"`
}
