package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTrainCallbackCancelHbResultResponse struct {
	pop.PopBaseResponse
	Response *PddTrainCallbackCancelHbResultResponseResponse `json:"response,omitempty"`
}

type PddTrainCallbackCancelHbResultResponseResponse struct {
	Code *int `json:"code,omitempty"`
	Msg *string `json:"msg,omitempty"`
}
