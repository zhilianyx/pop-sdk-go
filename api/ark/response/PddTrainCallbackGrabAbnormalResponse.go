package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTrainCallbackGrabAbnormalResponse struct {
	pop.PopBaseResponse
	Response *PddTrainCallbackGrabAbnormalResponseResponse `json:"response,omitempty"`
}

type PddTrainCallbackGrabAbnormalResponseResponse struct {
	Code *int `json:"code,omitempty"`
	Msg *string `json:"msg,omitempty"`
}
