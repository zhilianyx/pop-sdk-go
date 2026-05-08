package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGooodsSkuMeasurementListResponse struct {
	pop.PopBaseResponse
	GooodsSkuMeasurementListResponse *PddGooodsSkuMeasurementListResponseGooodsSkuMeasurementListResponse `json:"gooods_sku_measurement_list_response,omitempty"`
}

type PddGooodsSkuMeasurementListResponseGooodsSkuMeasurementListResponse struct {
	MeasurementList []PddGooodsSkuMeasurementListResponseGooodsSkuMeasurementListResponseMeasurementListItem `json:"measurement_list,omitempty"`
}

type PddGooodsSkuMeasurementListResponseGooodsSkuMeasurementListResponseMeasurementListItem struct {
	Code *string `json:"code,omitempty"`
	Desc *string `json:"desc,omitempty"`
}
