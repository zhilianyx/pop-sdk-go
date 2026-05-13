package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsCpsMallUnitChangeResponse struct {
	pop.PopBaseResponse
	GoodsCpsMallUnitChangeResponse *PddGoodsCpsMallUnitChangeResponseGoodsCpsMallUnitChangeResponse `json:"goods_cps_mall_unit_change_response,omitempty"`
}

type PddGoodsCpsMallUnitChangeResponseGoodsCpsMallUnitChangeResponse struct {
	Result *bool `json:"result,omitempty"`
}
