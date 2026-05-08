package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTrainCallbackReserveResponse struct {
	pop.PopBaseResponse
	Response *PddTrainCallbackReserveResponseResponse `json:"response,omitempty"`
}

type PddTrainCallbackReserveResponseResponse struct {
	Code *int `json:"code,omitempty"`
	Msg *string `json:"msg,omitempty"`
}
