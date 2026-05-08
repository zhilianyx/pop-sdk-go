package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddEinvoiceIssueInvoiceResultCallbackRuihongResponse struct {
	pop.PopBaseResponse
	Response *PddEinvoiceIssueInvoiceResultCallbackRuihongResponseResponse `json:"response,omitempty"`
}

type PddEinvoiceIssueInvoiceResultCallbackRuihongResponseResponse struct {
	Code *int `json:"code,omitempty"`
	Message *string `json:"message,omitempty"`
}
