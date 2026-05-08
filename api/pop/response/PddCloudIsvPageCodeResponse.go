package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudIsvPageCodeResponse struct {
	pop.PopBaseResponse
	Response *PddCloudIsvPageCodeResponseResponse `json:"response,omitempty"`
}

type PddCloudIsvPageCodeResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMessage *string `json:"errorMessage,omitempty"`
	PageCode *string `json:"pageCode,omitempty"`
	Success *bool `json:"success,omitempty"`
}
