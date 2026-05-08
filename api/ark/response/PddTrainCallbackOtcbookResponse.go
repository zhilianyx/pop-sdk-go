package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTrainCallbackOtcbookResponse struct {
	pop.PopBaseResponse
	Response *PddTrainCallbackOtcbookResponseResponse `json:"response,omitempty"`
}

type PddTrainCallbackOtcbookResponseResponse struct {
	Code *string `json:"code,omitempty"`
	Msg *string `json:"msg,omitempty"`
}
