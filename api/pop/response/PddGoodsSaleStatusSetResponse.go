package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsSaleStatusSetResponse struct {
	pop.PopBaseResponse
	GoodsSaleStatusSetResponse *PddGoodsSaleStatusSetResponseGoodsSaleStatusSetResponse `json:"goods_sale_status_set_response,omitempty"`
}

type PddGoodsSaleStatusSetResponseGoodsSaleStatusSetResponse struct {
	IsSuccess *bool `json:"is_success,omitempty"`
}
