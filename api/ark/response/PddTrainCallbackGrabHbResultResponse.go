package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTrainCallbackGrabHbResultResponse struct {
	pop.PopBaseResponse
	Response *PddTrainCallbackGrabHbResultResponseResponse `json:"response,omitempty"`
}

type PddTrainCallbackGrabHbResultResponseResponse struct {
	Code *int `json:"code,omitempty"`
	Msg *string `json:"msg,omitempty"`
}
