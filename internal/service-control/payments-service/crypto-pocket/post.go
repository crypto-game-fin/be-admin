package cryptopocket

import (
	"crypto-gambling-admin/internal/gorm"
	"crypto-gambling-admin/internal/gorm/repositories"
	"crypto-gambling-admin/internal/service-control/payments-service/dtos"
	"fmt"

	"github.com/google/uuid"
)

func UpdateBalByPaymentId(paymentID uuid.UUID, pocketDto dtos.CryptoPocket) error {
	if gorm.Db == nil {
		return fmt.Errorf("database connection is nil")
	}
	if pocketDto.Balance == "" {
		return nil
	}
	err := repositories.Repositories.CryptoPocket.UpdateBalByPaymentid(paymentID, pocketDto.TokenName, pocketDto.Network, pocketDto.Balance, pocketDto.IsMainnet)
	if err != nil {
		return fmt.Errorf("cannot update balance by payment id: %w", err)
	}
	return nil
}
