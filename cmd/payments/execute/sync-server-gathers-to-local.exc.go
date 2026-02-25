package payments_exc

import (
	requests "crypto-gambling-admin/internal"
	"crypto-gambling-admin/internal/gorm/models"
	"crypto-gambling-admin/internal/service-control/payments-service/dtos"
	"crypto-gambling-admin/internal/service-control/payments-service/gathers"
	"crypto-gambling-admin/internal/urls"
	"fmt"
)

func getGathersFromServer(isMainnet bool, page int, limit int) (error, *dtos.GatherPaginate) {
	var url string
	if isMainnet {
		url = urls.GetGatherMainnetPath
	} else {
		url = urls.GetGatherTestnetPath
	}

	httpClient := requests.NewHttpClient()
	queryParams := map[string]string{
		"limit": fmt.Sprint(limit),
		"page":  fmt.Sprint(page),
	}

	err, _, dataStr := httpClient.Get(url, queryParams)
	if err != nil {
		return err, nil
	}
	err, dataObj := gathers.ParseGatherPaginate(dataStr)
	if err != nil {
		return err, nil
	}

	return nil, dataObj
}

func isGatherSubmitted(gather *dtos.Gather, unSubbmitGahers []*models.Gather) bool {
	for _, unSubbmitGather := range unSubbmitGahers {
		if gather.TransactionID.TxSignature == unSubbmitGather.SignatureTx {
			return true
		}
	}
	return false
}

func SyncServerGathersToLocal(isMainnet bool) (int, int) {
	totalGathersSubmitted := 0

	unSubbmitGahers, err := gathers.GetUnSubmitGathers()
	if len(unSubbmitGahers) <= 0 {
		fmt.Println("No gathers to sync")
		return 0, 0
	}

	err, dataPaginate := getGathersFromServer(isMainnet, 1, 10)
	if err != nil {
		fmt.Println(err)
		return 0, 0
	}

	totalPages := dataPaginate.TotalPages
	fmt.Printf("Total pages to fetch: %d\n", totalPages)

	gathersSubmittedCountChan := make(chan int, totalPages)

	for page := 1; page <= totalPages; page++ {
		go func() {
			newGathersSubmittedCount := 0

			err, gathersFromServer := getGathersFromServer(isMainnet, page, 10)
			if err != nil {
				fmt.Printf("Error fetching gathers %d: %v\n", page, err)
				return
			}

			for _, gather := range gathersFromServer.Data {
				if isGatherSubmitted(&gather, unSubbmitGahers) {
					err := gathers.UpdateGatherByTxHash(gather.TransactionID.TxSignature)
					if err != nil {
						fmt.Printf("Error updating gather with txHash %s: %v\n", gather.TransactionID.TxSignature, err)
						continue
					}

					newGathersSubmittedCount++
				}
			}
			gathersSubmittedCountChan <- newGathersSubmittedCount
		}()
	}

	for i := 0; i < totalPages; i++ {
		totalGathersSubmitted += <-gathersSubmittedCountChan
	}

	return len(unSubbmitGahers), totalGathersSubmitted
}
