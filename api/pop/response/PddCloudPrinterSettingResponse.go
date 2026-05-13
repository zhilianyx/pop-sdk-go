package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddCloudPrinterSettingResponse struct {
	pop.PopBaseResponse
	Response *PddCloudPrinterSettingResponseResponse `json:"response,omitempty"`
}

type PddCloudPrinterSettingResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddCloudPrinterSettingResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddCloudPrinterSettingResponseResponseResult struct {
	CloudPrinterSettingResult *bool `json:"cloud_printer_setting_result,omitempty"`
}
