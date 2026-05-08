package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTrainCallbackChangeReserveResponse struct {
	pop.PopBaseResponse
	Response *PddTrainCallbackChangeReserveResponseResponse `json:"response,omitempty"`
}

type PddTrainCallbackChangeReserveResponseResponse struct {
	Code *int `json:"code,omitempty"`
	Msg *string `json:"msg,omitempty"`
}
