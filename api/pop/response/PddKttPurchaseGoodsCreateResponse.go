package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttPurchaseGoodsCreateResponse struct {
	pop.PopBaseResponse
	Response *PddKttPurchaseGoodsCreateResponseResponse `json:"response,omitempty"`
}

type PddKttPurchaseGoodsCreateResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddKttPurchaseGoodsCreateResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKttPurchaseGoodsCreateResponseResponseResult struct {
	IsAllSuccess *bool `json:"isAllSuccess,omitempty"`
}
