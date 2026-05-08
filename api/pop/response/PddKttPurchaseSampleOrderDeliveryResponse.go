package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttPurchaseSampleOrderDeliveryResponse struct {
	pop.PopBaseResponse
	Response *PddKttPurchaseSampleOrderDeliveryResponseResponse `json:"response,omitempty"`
}

type PddKttPurchaseSampleOrderDeliveryResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKttPurchaseSampleOrderDeliveryResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKttPurchaseSampleOrderDeliveryResponseResponseResult struct {
	IsAllSuccess *bool `json:"is_all_success,omitempty"`
}
