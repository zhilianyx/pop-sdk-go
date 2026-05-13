package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddCloudPrinterBindResponse struct {
	pop.PopBaseResponse
	CloudPrinterBindResponse *PddCloudPrinterBindResponseCloudPrinterBindResponse `json:"cloud_printer_bind_response,omitempty"`
}

type PddCloudPrinterBindResponseCloudPrinterBindResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddCloudPrinterBindResponseCloudPrinterBindResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddCloudPrinterBindResponseCloudPrinterBindResponseResult struct {
	Result *bool `json:"result,omitempty"`
	ShareCode *string `json:"shareCode,omitempty"`
}
