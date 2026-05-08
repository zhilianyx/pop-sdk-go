package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsOnlinedeliveryPaymentStatusResponse struct {
	pop.PopBaseResponse
	Response *PddLogisticsOnlinedeliveryPaymentStatusResponseResponse `json:"response,omitempty"`
}

type PddLogisticsOnlinedeliveryPaymentStatusResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddLogisticsOnlinedeliveryPaymentStatusResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddLogisticsOnlinedeliveryPaymentStatusResponseResponseResult struct {
	SignStatus *int `json:"signStatus,omitempty"`
	SignStatusDesc *string `json:"signStatusDesc,omitempty"`
	Signed *bool `json:"signed,omitempty"`
}
