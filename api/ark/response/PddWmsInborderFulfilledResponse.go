package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddWmsInborderFulfilledResponse struct {
	pop.PopBaseResponse
	Response *PddWmsInborderFulfilledResponseResponse `json:"response,omitempty"`
}

type PddWmsInborderFulfilledResponseResponse struct {
	Code *string `json:"code,omitempty"`
	Flag *string `json:"flag,omitempty"`
	Message *string `json:"message,omitempty"`
}
