package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddServiceAftersalesPhoneQueryResponse struct {
	pop.PopBaseResponse
	Response *PddServiceAftersalesPhoneQueryResponseResponse `json:"response,omitempty"`
}

type PddServiceAftersalesPhoneQueryResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddServiceAftersalesPhoneQueryResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddServiceAftersalesPhoneQueryResponseResponseResult struct {
	DegradeReal *bool `json:"degradeReal,omitempty"`
	ExpiredTime *int64 `json:"expiredTime,omitempty"`
	ExtensionNumber *string `json:"extensionNumber,omitempty"`
	RealNumber *string `json:"realNumber,omitempty"`
	VirtualNumber *string `json:"virtualNumber,omitempty"`
}
