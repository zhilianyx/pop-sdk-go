package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttPurchaseSampleOrderLogisticReplaceResponse struct {
	pop.PopBaseResponse
	Response *PddKttPurchaseSampleOrderLogisticReplaceResponseResponse `json:"response,omitempty"`
}

type PddKttPurchaseSampleOrderLogisticReplaceResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddKttPurchaseSampleOrderLogisticReplaceResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKttPurchaseSampleOrderLogisticReplaceResponseResponseResult struct {
	IsAllSuccess *bool `json:"isAllSuccess,omitempty"`
}
