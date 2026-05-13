package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddCloudLogisticsOnlineSendResponse struct {
	pop.PopBaseResponse
	LogisticsOnlineSendResponse *PddCloudLogisticsOnlineSendResponseLogisticsOnlineSendResponse `json:"logistics_online_send_response,omitempty"`
}

type PddCloudLogisticsOnlineSendResponseLogisticsOnlineSendResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	IsSuccess *bool `json:"is_success,omitempty"`
	SubCode *int `json:"sub_code,omitempty"`
	SubMsg *string `json:"sub_msg,omitempty"`
}
