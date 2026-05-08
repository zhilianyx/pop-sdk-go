package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddServiceAftersalesBizactionNotifyResponse struct {
	pop.PopBaseResponse
	Response *PddServiceAftersalesBizactionNotifyResponseResponse `json:"response,omitempty"`
}

type PddServiceAftersalesBizactionNotifyResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Success *bool `json:"success,omitempty"`
}
