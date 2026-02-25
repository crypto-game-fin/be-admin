package gathers

import (
	"crypto-gambling-admin/internal/service-control/payments-service/dtos"
	"crypto-gambling-admin/utils"
)

func ParseGatherPaginate(dataGather string) (error, *dtos.GatherPaginate) {
	var dataPaginate dtos.GatherPaginate
	parseDataPaginateErr := utils.ParseJSON([]byte(dataGather), &dataPaginate)
	if parseDataPaginateErr != nil {
		return parseDataPaginateErr, nil
	}
	return nil, &dataPaginate
}

func ParseGathers(dataGather string) (error, []dtos.Gather) {
	var dataGathers []dtos.Gather
	parseDataGathersErr := utils.ParseJSON([]byte(dataGather), &dataGathers)
	if parseDataGathersErr != nil {
		return parseDataGathersErr, nil
	}
	return nil, dataGathers
}
