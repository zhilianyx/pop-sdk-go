package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddEinvoiceMallRegisterResultResponse struct {
	pop.PopBaseResponse
	Response *PddEinvoiceMallRegisterResultResponseResponse `json:"response,omitempty"`
}

type PddEinvoiceMallRegisterResultResponseResponse struct {
	Code *int `json:"code,omitempty"`
	Message *string `json:"message,omitempty"`
}
