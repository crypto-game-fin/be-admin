package repositories

import (
	"crypto-gambling-admin/internal/gorm/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PaymentRepository interface {
	GetAllIds() ([]uuid.UUID, error)
	GetPayments() ([]models.Payment, error)
}

type paymentRepository struct {
	db *gorm.DB
}

func (r *paymentRepository) GetAllIds() ([]uuid.UUID, error) {
	var paymentIds []uuid.UUID
	err := r.db.Model(&models.Payment{}).Pluck("id", &paymentIds).Error
	return paymentIds, err
}

func (r *paymentRepository) GetPayments() ([]models.Payment, error) {
	var payments []models.Payment
	err := r.db.Preload("CryptoPockets").Find(&payments).Error
	return payments, err
}

func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentRepository{db: db}
}
