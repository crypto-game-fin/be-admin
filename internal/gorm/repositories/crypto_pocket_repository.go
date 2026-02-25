package repositories

import (
	"crypto-gambling-admin/internal/gorm/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CryptoPocketRepository interface {
	UpdateBalByPaymentid(paymentID uuid.UUID, tokenName string, network string, newBal string, isMainnet bool) error
	GetByPaymentId(paymentID uuid.UUID) ([]models.CryptoPocket, error)
}

type cryptoPocketRepository struct {
	db *gorm.DB
}

func (r *cryptoPocketRepository) UpdateBalByPaymentid(paymentID uuid.UUID, tokenName string, network string, newBal string, isMainnet bool) error {
	err := r.db.Model(&models.CryptoPocket{}).
		Where("payment_id = ? AND token_name = ? AND network = ? AND is_mainnet = ?", paymentID, tokenName, network, isMainnet).
		Update("balance", newBal).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *cryptoPocketRepository) GetByPaymentId(paymentID uuid.UUID) ([]models.CryptoPocket, error) {
	var pockets []models.CryptoPocket
	err := r.db.Where("payment_id = ?", paymentID).Find(&pockets).Error
	if err != nil {
		return nil, err
	}
	return pockets, nil
}

func NewCryptoPocketRepository(db *gorm.DB) CryptoPocketRepository {
	return &cryptoPocketRepository{db: db}
}
