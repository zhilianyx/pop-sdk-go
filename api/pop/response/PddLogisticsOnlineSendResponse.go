package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsOnlineSendResponse struct {
	pop.PopBaseResponse
	LogisticsOnlineSendResponse *PddLogisticsOnlineSendResponseLogisticsOnlineSendResponse `json:"logistics_online_send_response,omitempty"`
}

type PddLogisticsOnlineSendResponseLogisticsOnlineSendResponse struct {
	IsSuccess *bool `json:"is_success,omitempty"`
}
