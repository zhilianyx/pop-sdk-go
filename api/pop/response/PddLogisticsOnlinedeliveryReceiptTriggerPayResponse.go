package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsOnlinedeliveryReceiptTriggerPayResponse struct {
	pop.PopBaseResponse
	Response *PddLogisticsOnlinedeliveryReceiptTriggerPayResponseResponse `json:"response,omitempty"`
}

type PddLogisticsOnlinedeliveryReceiptTriggerPayResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddLogisticsOnlinedeliveryReceiptTriggerPayResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddLogisticsOnlinedeliveryReceiptTriggerPayResponseResponseResult struct {
	Result *bool `json:"result,omitempty"`
}
