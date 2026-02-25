package payments

import (
	"crypto-gambling-admin/internal/gorm"
	"crypto-gambling-admin/internal/gorm/models"
	"crypto-gambling-admin/internal/gorm/repositories"
	cryptopocket "crypto-gambling-admin/internal/service-control/payments-service/crypto-pocket"
	"crypto-gambling-admin/utils"
	"fmt"
)

func SyncPaymentsFromServer() (error, int) {
	if gorm.Db == nil {
		return fmt.Errorf("database connection is nil"), 0
	}

	existingIds, err := repositories.Repositories.Payment.GetAllIds()
	if err != nil {
		return fmt.Errorf("cannot get existing payment IDs: %w", err), 0
	}

	err, firstPage := GetPaymentsFromServer(1, 10)
	if err != nil {
		return fmt.Errorf("cannot get first page of payments: %w", err), 0
	}

	totalPages := firstPage.TotalPages
	fmt.Printf("Total pages to fetch: %d\n", totalPages)

	newPaymentCountChan := make(chan int, totalPages)

	for page := 1; page <= totalPages; page++ {
		go func(page int) {
			newPaymentCount := 0

			err, payments := GetPaymentsFromServer(page, 10)
			if err != nil {
				fmt.Printf("Error fetching page %d: %v\n", page, err)
				newPaymentCountChan <- newPaymentCount
				return
			}

			for _, payment := range payments.Data {
				if !utils.IsIdExist(existingIds, payment.ID) {
					var pockets []models.CryptoPocket
					for _, pocket := range payment.CryptoPockets {
						pockets = append(pockets, models.CryptoPocket{
							ID:            pocket.ID,
							PaymentID:     payment.ID,
							TokenName:     pocket.TokenName,
							Network:       pocket.Network,
							CryptedWallet: pocket.CryptedWallet,
							AddressWallet: pocket.AddressWallet,
							IsMainnet:     pocket.IsMainnet,
							Balance:       pocket.Balance,
						})
					}
					newPayment := models.Payment{
						ID:                 payment.ID,
						UserID:             payment.UserID,
						CreditID:           payment.CreditID,
						PreferenceFiatType: payment.PreferenceFiatType,
						CryptoPockets:      pockets,
					}

					tx := gorm.Db.Db.Begin()
					err = tx.Create(&newPayment).Error
					if err != nil {
						tx.Rollback()
						fmt.Printf("Error inserting payment with ID %s: %v\n", payment.ID, err)
						continue
					}
					tx.Commit()
					newPaymentCount++
				} else {
					fmt.Printf("Update balance for Payment ID %s\n", payment.ID)
					existingPockets, err := repositories.Repositories.CryptoPocket.GetByPaymentId(payment.ID)
					if err != nil {
						fmt.Printf("Error getting existing pockets for payment %s: %v\n", payment.ID, err)
						continue
					}

					for _, serverPocket := range payment.CryptoPockets {
						// Find matching pocket in existing pockets
						for _, existingPocket := range existingPockets {
							// Only update if token, network, and isMainnet match
							if existingPocket.TokenName == serverPocket.TokenName &&
								existingPocket.Network == serverPocket.Network &&
								existingPocket.IsMainnet == serverPocket.IsMainnet {
								err = cryptopocket.UpdateBalByPaymentId(payment.ID, serverPocket)
								if err != nil {
									fmt.Printf("Error updating balance tokenName %s network %s : %v\n", serverPocket.TokenName, serverPocket.Network, err)
								}
								break
							}
						}
					}
				}
			}
			newPaymentCountChan <- newPaymentCount
		}(page)
	}

	totalNewPayments := 0
	for i := 0; i < totalPages; i++ {
		totalNewPayments += <-newPaymentCountChan
	}

	return nil, totalNewPayments
}
