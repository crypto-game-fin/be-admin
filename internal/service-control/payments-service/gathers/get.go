package gathers

import (
	"crypto-gambling-admin/internal/gorm/models"
	"crypto-gambling-admin/internal/gorm/repositories"
)

func GetUnSubmitGathers() ([]*models.Gather, error) {
	gathers, err := repositories.Repositories.Gather.GetUnSubmitGathers()
	if err != nil {
		return nil, err
	}
	return gathers, nil
}
