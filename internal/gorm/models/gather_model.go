package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Gather struct {
	gorm.Model
	ID             uuid.UUID    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	CryptoPocketId uuid.UUID    `gorm:"type:uuid;not null" json:"crypto_pocket_id"`
	CryptoPocket   CryptoPocket `gorm:"foreignKey:CryptoPocketId" json:"crypto_pocket"`
	SignatureTx    string       `gorm:"type:varchar(255);not null" json:"signature_tx"`
	IsSubmit       bool         `gorm:"type:boolean;default:false;not null" json:"is_submit"`
}
