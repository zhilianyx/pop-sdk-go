package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddReservedMedicineLogisticsUploadResponse struct {
	pop.PopBaseResponse
	Response *PddReservedMedicineLogisticsUploadResponseResponse `json:"response,omitempty"`
}

type PddReservedMedicineLogisticsUploadResponseResponse struct {
	Code *int `json:"code,omitempty"`
	Msg *string `json:"msg,omitempty"`
}
