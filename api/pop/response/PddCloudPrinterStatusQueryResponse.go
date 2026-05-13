package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddCloudPrinterStatusQueryResponse struct {
	pop.PopBaseResponse
	Response *PddCloudPrinterStatusQueryResponseResponse `json:"response,omitempty"`
}

type PddCloudPrinterStatusQueryResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddCloudPrinterStatusQueryResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddCloudPrinterStatusQueryResponseResponseResult struct {
	PrinterId *string `json:"printer_id,omitempty"`
	SignalStrength *string `json:"signal_strength,omitempty"`
	SignalStrengthFriendly *int `json:"signal_strength_friendly,omitempty"`
	Status *string `json:"status,omitempty"`
}
