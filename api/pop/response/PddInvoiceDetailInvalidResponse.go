package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddInvoiceDetailInvalidResponse struct {
	pop.PopBaseResponse
	InvoiceDetailInvalidResponse *PddInvoiceDetailInvalidResponseInvoiceDetailInvalidResponse `json:"invoice_detail_invalid_response,omitempty"`
}

type PddInvoiceDetailInvalidResponseInvoiceDetailInvalidResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddInvoiceDetailInvalidResponseInvoiceDetailInvalidResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddInvoiceDetailInvalidResponseInvoiceDetailInvalidResponseResult struct {
	Result *bool `json:"result,omitempty"`
}
