package repositories

import (
	"crypto-gambling-admin/internal/gorm/models"

	"gorm.io/gorm"
)

type GatherRepository interface {
	GetByID(id uint) (*models.Gather, error)
	Create(gather *models.Gather) error
	GetUnSubmitGathers() ([]*models.Gather, error)
}

type gatherRepository struct {
	db *gorm.DB
}

func (r *gatherRepository) GetByID(id uint) (*models.Gather, error) {
	var gather models.Gather
	err := r.db.First(&gather, id).Error
	return &gather, err
}

func (r *gatherRepository) Create(gather *models.Gather) error {
	return r.db.Create(gather).Error
}

func (r *gatherRepository) GetUnSubmitGathers() ([]*models.Gather, error) {
	var gathers []*models.Gather
	if err := r.db.
		Where("is_submit = ?", false).
		Preload("CryptoPocket").
		Find(&gathers).Error; err != nil {
		return nil, err
	}
	return gathers, nil

}

func NewGatherRepository(db *gorm.DB) GatherRepository {
	return &gatherRepository{db: db}
}
