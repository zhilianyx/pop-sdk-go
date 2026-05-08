package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTrainCallbackChangeConfirmResponse struct {
	pop.PopBaseResponse
	Response *PddTrainCallbackChangeConfirmResponseResponse `json:"response,omitempty"`
}

type PddTrainCallbackChangeConfirmResponseResponse struct {
	Code *int `json:"code,omitempty"`
	Msg *string `json:"msg,omitempty"`
}
