package payments

import (
	requests "crypto-gambling-admin/internal"
	"crypto-gambling-admin/internal/service-control/payments-service/dtos"
	"crypto-gambling-admin/internal/urls"
	"crypto-gambling-admin/utils"
	"fmt"
)

func parsePayment(dataPayment string) (error, *dtos.PaymentPaginate) {
	var dataPaginate dtos.PaymentPaginate
	parseDataPaginateErr := utils.ParseJSON([]byte(dataPayment), &dataPaginate)
	if parseDataPaginateErr != nil {
		return parseDataPaginateErr, nil
	}
	return nil, &dataPaginate
}

func GetPaymentsFromServer(page, limit int) (error, *dtos.PaymentPaginate) {
	httpClient := requests.NewHttpClient()
	queryParams := map[string]string{
		"limit": fmt.Sprint(limit),
		"page":  fmt.Sprint(page),
	}
	err, _, dataStr := httpClient.Get(urls.GetPaymentMainnetPath, queryParams)
	if err != nil {
		return err, nil
	}
	err, dataObj := parsePayment(dataStr)
	if err != nil {
		return err, nil
	}

	return nil, dataObj
}
