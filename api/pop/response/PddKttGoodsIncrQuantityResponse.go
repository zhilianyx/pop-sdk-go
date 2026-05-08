package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttGoodsIncrQuantityResponse struct {
	pop.PopBaseResponse
	KttGoodsIncrQuantityResponse *PddKttGoodsIncrQuantityResponseKttGoodsIncrQuantityResponse `json:"ktt_goods_incr_quantity_response,omitempty"`
}

type PddKttGoodsIncrQuantityResponseKttGoodsIncrQuantityResponse struct {
	Success *bool `json:"success,omitempty"`
}
