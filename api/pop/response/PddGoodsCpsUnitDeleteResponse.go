package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsCpsUnitDeleteResponse struct {
	pop.PopBaseResponse
	GoodsCpsUnitDeleteResponse *PddGoodsCpsUnitDeleteResponseGoodsCpsUnitDeleteResponse `json:"goods_cps_unit_delete_response,omitempty"`
}

type PddGoodsCpsUnitDeleteResponseGoodsCpsUnitDeleteResponse struct {
	Success *bool `json:"success,omitempty"`
}
