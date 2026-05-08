package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTrainCallbackRefundConfirmResponse struct {
	pop.PopBaseResponse
	Response *PddTrainCallbackRefundConfirmResponseResponse `json:"response,omitempty"`
}

type PddTrainCallbackRefundConfirmResponseResponse struct {
	Code *int `json:"code,omitempty"`
	Msg *string `json:"msg,omitempty"`
}
