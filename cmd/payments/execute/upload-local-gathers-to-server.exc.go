package payments_exc

import (
	requests "crypto-gambling-admin/internal"
	"crypto-gambling-admin/internal/gorm/models"
	"crypto-gambling-admin/internal/service-control/payments-service/dtos"
	"crypto-gambling-admin/internal/service-control/payments-service/gathers"
	"crypto-gambling-admin/internal/urls"
	"crypto-gambling-admin/utils"
	"fmt"
)

func isGatherTxSuccess(gather *models.Gather) bool {
	var isTxSuccess bool
	evmClient, err := utils.GetClientbyPocket(&gather.CryptoPocket)
	if err != nil {
		return false
	}
	txRecipt, err := evmClient.GetTxReceipt(gather.SignatureTx)
	if err != nil {
		return false
	}
	if txRecipt.Status == 1 {
		isTxSuccess = true
	} else {
		isTxSuccess = false
	}
	return isTxSuccess
}

func getInsertGathersDTO() []*dtos.InsertGathersDTO {
	gathersDtos := make([]*dtos.InsertGathersDTO, 0)

	unSubmitGather, err := gathers.GetUnSubmitGathers()
	if err != nil {
		return nil
	}

	groupedGathers := make(map[string][]dtos.Tx)

	for _, gather := range unSubmitGather {
		if isGatherTxSuccess(gather) {
			tx := dtos.Tx{
				Network:     gather.CryptoPocket.Network,
				TokenName:   gather.CryptoPocket.TokenName,
				SignatureTx: gather.SignatureTx,
			}

			paymentID := gather.CryptoPocket.PaymentID.String()
			groupedGathers[paymentID] = append(groupedGathers[paymentID], tx)
		}
	}

	for paymentID, txs := range groupedGathers {
		insertGathersDTO := dtos.InsertGathersDTO{
			PaymentID: paymentID,
			Txs:       txs,
		}
		gathersDtos = append(gathersDtos, &insertGathersDTO)
	}

	return gathersDtos
}

func UploadLocalGathersToServer(isMainnet bool) (int, int) {
	var url string
	if isMainnet {
		url = urls.InsertGatherMainnetPath
	} else {
		url = urls.InsertGatherTestnetPath
	}

	insertGathersDTOs := getInsertGathersDTO()
	submttedGathers := 0
	if len(insertGathersDTOs) == 0 {
		return 0, 0
	}
	insertGathersDTOs = insertGathersDTOs[:1]
	for _, insertGathersDTO := range insertGathersDTOs {
		fmt.Println("Payment ID: ", insertGathersDTO.PaymentID)
		httpClient := requests.NewHttpClient()

		errPost, _, insertGathersRespString := httpClient.Post(url, insertGathersDTO)
		if errPost != nil {
			fmt.Println(errPost)
			continue
		}
		errParsed, newGathers := gathers.ParseGathers(insertGathersRespString)
		if errParsed != nil {
			fmt.Println("Error parse gathers", errParsed)
			continue
		}

		for _, newGather := range newGathers {
			fmt.Printf("Token Name: %s Network: %s", newGather.CryptoPocketID.TokenName, newGather.CryptoPocketID.Network)
			fmt.Println("UpdateGatherByTxHash ", newGather.TransactionID.TxSignature)
			errUpdateIsSubmit := gathers.UpdateGatherByTxHash(newGather.TransactionID.TxSignature)
			if errUpdateIsSubmit != nil {
				fmt.Println(errUpdateIsSubmit)
				continue
			}
			fmt.Println("Update is submit success")
			submttedGathers++
		}
	}

	var totalNewGathersToSubmit int
	for _, insertGathersDTO := range insertGathersDTOs {
		totalNewGathersToSubmit += len(insertGathersDTO.Txs)
	}

	return totalNewGathersToSubmit, submttedGathers
}
