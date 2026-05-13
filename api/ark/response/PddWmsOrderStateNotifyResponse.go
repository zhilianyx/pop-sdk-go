package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddWmsOrderStateNotifyResponse struct {
	pop.PopBaseResponse
	Response *PddWmsOrderStateNotifyResponseResponse `json:"response,omitempty"`
}

type PddWmsOrderStateNotifyResponseResponse struct {
	Code *string `json:"code,omitempty"`
	Flag *string `json:"flag,omitempty"`
	Message *string `json:"message,omitempty"`
}
