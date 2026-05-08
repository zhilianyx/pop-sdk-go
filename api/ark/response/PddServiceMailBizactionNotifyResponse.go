package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddServiceMailBizactionNotifyResponse struct {
	pop.PopBaseResponse
	Response *PddServiceMailBizactionNotifyResponseResponse `json:"response,omitempty"`
}

type PddServiceMailBizactionNotifyResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Flag *bool `json:"flag,omitempty"`
}
