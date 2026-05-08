package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTrainCallbackGrabResponse struct {
	pop.PopBaseResponse
	Response *PddTrainCallbackGrabResponseResponse `json:"response,omitempty"`
}

type PddTrainCallbackGrabResponseResponse struct {
	Code *int `json:"code,omitempty"`
	Msg *string `json:"msg,omitempty"`
}
