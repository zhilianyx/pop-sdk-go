package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddServiceAftersalesSignNotifyResponse struct {
	pop.PopBaseResponse
	Response *PddServiceAftersalesSignNotifyResponseResponse `json:"response,omitempty"`
}

type PddServiceAftersalesSignNotifyResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Success *bool `json:"success,omitempty"`
}
