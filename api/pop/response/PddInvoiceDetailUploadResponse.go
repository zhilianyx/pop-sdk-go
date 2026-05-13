package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddInvoiceDetailUploadResponse struct {
	pop.PopBaseResponse
	InvoiceDetailUploadResponse *PddInvoiceDetailUploadResponseInvoiceDetailUploadResponse `json:"invoice_detail_upload_response,omitempty"`
}

type PddInvoiceDetailUploadResponseInvoiceDetailUploadResponse struct {
	SerialNo *string `json:"serial_no,omitempty"`
}
