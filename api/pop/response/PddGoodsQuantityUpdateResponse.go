package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsQuantityUpdateResponse struct {
	pop.PopBaseResponse
	GoodsQuantityUpdateResponse *PddGoodsQuantityUpdateResponseGoodsQuantityUpdateResponse `json:"goods_quantity_update_response,omitempty"`
}

type PddGoodsQuantityUpdateResponseGoodsQuantityUpdateResponse struct {
	IsSuccess *bool `json:"is_success,omitempty"`
}
