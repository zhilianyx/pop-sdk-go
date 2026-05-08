package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTrainCallbackConfirmPayResponse struct {
	pop.PopBaseResponse
	Response *PddTrainCallbackConfirmPayResponseResponse `json:"response,omitempty"`
}

type PddTrainCallbackConfirmPayResponseResponse struct {
	Code *int `json:"code,omitempty"`
	Msg *string `json:"msg,omitempty"`
}
