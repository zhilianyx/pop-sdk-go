package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddCloudWebsessionSendResponse struct {
	pop.PopBaseResponse
	SendResponse *PddCloudWebsessionSendResponseSendResponse `json:"send_response,omitempty"`
}

type PddCloudWebsessionSendResponseSendResponse struct {
	ResList []PddCloudWebsessionSendResponseSendResponseResListItem `json:"res_list,omitempty"`
	IsSuccess *bool `json:"is_success,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	SubMsg *string `json:"sub_msg,omitempty"`
	SubCode *int `json:"sub_code,omitempty"`
	ErrorCode *int `json:"error_code,omitempty"`
}

type PddCloudWebsessionSendResponseSendResponseResListItem struct {
	Key *string `json:"key,omitempty"`
	Success *bool `json:"success,omitempty"`
	ErrorInfo *string `json:"error_info,omitempty"`
}
