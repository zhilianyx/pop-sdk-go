package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddServiceAftersalesVerifyCheckResponse struct {
	pop.PopBaseResponse
	Response *PddServiceAftersalesVerifyCheckResponseResponse `json:"response,omitempty"`
}

type PddServiceAftersalesVerifyCheckResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Success *bool `json:"success,omitempty"`
}
