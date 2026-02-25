package payments

import (
	"crypto-gambling-admin/internal/gorm"
	"crypto-gambling-admin/internal/gorm/models"
	"crypto-gambling-admin/internal/gorm/repositories"
	"fmt"
)

func GetPayments() ([]models.Payment, error) {
	if gorm.Db == nil {
		return nil, fmt.Errorf("database connection is nil")
	}
	payments, err := repositories.Repositories.Payment.GetPayments()
	if err != nil {
		return nil, fmt.Errorf("cannot get payments: %w", err)
	}
	return payments, nil
}
