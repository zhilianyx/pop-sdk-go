package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTrainCallbackMessageVerifyResponse struct {
	pop.PopBaseResponse
	Response *PddTrainCallbackMessageVerifyResponseResponse `json:"response,omitempty"`
}

type PddTrainCallbackMessageVerifyResponseResponse struct {
	Code *int `json:"code,omitempty"`
	Message *string `json:"message,omitempty"`
}
