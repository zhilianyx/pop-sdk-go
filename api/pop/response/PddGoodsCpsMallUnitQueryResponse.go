package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsCpsMallUnitQueryResponse struct {
	pop.PopBaseResponse
	GoodsCpsMallUnitQueryResponse *PddGoodsCpsMallUnitQueryResponseGoodsCpsMallUnitQueryResponse `json:"goods_cps_mall_unit_query_response,omitempty"`
}

type PddGoodsCpsMallUnitQueryResponseGoodsCpsMallUnitQueryResponse struct {
	Rate *int `json:"rate,omitempty"`
	RateToBe *int `json:"rate_to_be,omitempty"`
	RateToBeDay *string `json:"rate_to_be_day,omitempty"`
	Status *int `json:"status,omitempty"`
	StatusToBe *int `json:"status_to_be,omitempty"`
	StatusToBeDay *string `json:"status_to_be_day,omitempty"`
}
