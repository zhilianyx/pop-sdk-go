package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsOnlinedeliveryReceiptCancelResponse struct {
	pop.PopBaseResponse
	Response *PddLogisticsOnlinedeliveryReceiptCancelResponseResponse `json:"response,omitempty"`
}

type PddLogisticsOnlinedeliveryReceiptCancelResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddLogisticsOnlinedeliveryReceiptCancelResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddLogisticsOnlinedeliveryReceiptCancelResponseResponseResult struct {
	Result *bool `json:"result,omitempty"`
}
