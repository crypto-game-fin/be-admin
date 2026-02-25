package payments_exc

import (
	"crypto-gambling-admin/internal/gorm/models"
	"crypto-gambling-admin/internal/service-control/payments-service/payments"
	"crypto-gambling-admin/utils"
	"fmt"
	"sync"

	"github.com/google/uuid"
)

type PaymentId uuid.UUID

func GetPaymentsHasBalDB(isMainnet bool) (map[uuid.UUID][]*models.CryptoPocket, error) {
	payments, err := payments.GetPayments()
	if err != nil {
		return nil, fmt.Errorf("cannot get payments: %w", err)
	}
	if len(payments) == 0 {
		return nil, fmt.Errorf("no payments found")
	}

	var paymentsHasBalance = make(map[uuid.UUID][]*models.CryptoPocket)
	for _, payment := range payments {
		filteredPockets := utils.FilterPocket(payment.CryptoPockets, isMainnet)
		for _, pocket := range filteredPockets {
			shouldAdd, err := utils.CheckPocketDb(pocket)
			if err != nil {
				continue
			}
			if shouldAdd {
				paymentsHasBalance[payment.ID] = append(paymentsHasBalance[payment.ID], &pocket)
			}
		}
	}

	return paymentsHasBalance, nil
}

func GetPaymentsHasBalBlockchain(isMainnet bool) (map[uuid.UUID][]*models.CryptoPocket, error) {
	var paymentsHasBalance = make(map[uuid.UUID][]*models.CryptoPocket)

	payments, err := payments.GetPayments()
	if err != nil {
		return nil, fmt.Errorf("cannot get payments: %s", err)
	}

	for _, payment := range payments {
		filteredPockets := utils.FilterPocket(payment.CryptoPockets, isMainnet)
		for _, pocket := range filteredPockets {
			shouldAdd, err := utils.CheckPocket(pocket)
			if err != nil {
				// fmt.Printf("Payment ID: %s, Token Name: %s, Network: %s, Error: %s\n", payment.ID, pocket.TokenName, pocket.Network, err)
				continue
			}
			if shouldAdd {
				paymentsHasBalance[payment.ID] = append(paymentsHasBalance[payment.ID], &pocket)
			}
		}
	}

	return paymentsHasBalance, nil
}

func GetPaymentsHasBalBlockchainCon(isMainnet bool) (map[uuid.UUID][]*models.CryptoPocket, error) {
	var paymentsHasBalance = make(map[uuid.UUID][]*models.CryptoPocket)

	payments, err := payments.GetPayments()
	if err != nil {
		return nil, fmt.Errorf("cannot get payments: %s", err)
	}

	chanAddPocket := make(chan *utils.AddPocketByPaymentId, len(payments)*len(payments[0].CryptoPockets))
	chanErrors := make(chan error, len(payments)*len(payments[0].CryptoPockets))
	var wg sync.WaitGroup

	for _, payment := range payments {
		filteredPockets := utils.FilterPocket(payment.CryptoPockets, isMainnet)
		for _, pocket := range filteredPockets {
			wg.Add(1)
			go func(paymentId uuid.UUID, pocket models.CryptoPocket) {
				defer wg.Done()
				utils.CheckPocketCon(paymentId, pocket, chanAddPocket, chanErrors)
			}(payment.ID, pocket)
		}
	}

	go func() {
		wg.Wait()
		close(chanAddPocket)
		close(chanErrors)
	}()

	for addPocket := range chanAddPocket {
		paymentsHasBalance[addPocket.PaymentID] = append(paymentsHasBalance[addPocket.PaymentID], &addPocket.Pocket)
	}

	for err := range chanErrors {
		if err != nil {
			fmt.Println(err)
		}
	}

	return paymentsHasBalance, nil
}
