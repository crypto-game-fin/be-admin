package gathers

import (
	"crypto-gambling-admin/internal/gorm"
	"crypto-gambling-admin/internal/gorm/models"
	"fmt"
)

func InsertGather(pocket *models.CryptoPocket, txHash string) (*models.Gather, error) {
	if gorm.Db == nil {
		return nil, fmt.Errorf("database connection is nil")
	}
	newGather := models.Gather{}
	newGather.CryptoPocketId = pocket.ID
	newGather.SignatureTx = txHash
	newGather.IsSubmit = false
	newGather.CryptoPocket = *pocket

	tx := gorm.Db.Db.Begin()
	if err := tx.Create(&newGather).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	tx.Commit()
	return &newGather, nil
}

func UpdateGatherByTxHash(txHash string) error {
	if gorm.Db == nil {
		return fmt.Errorf("database connection is nil")
	}
	tx := gorm.Db.Db.Begin()
	if err := tx.Model(&models.Gather{}).Where("signature_tx = ?", txHash).Update("is_submit", true).Error; err != nil {
		tx.Rollback()
		return err
	}
	tx.Commit()
	return nil
}
