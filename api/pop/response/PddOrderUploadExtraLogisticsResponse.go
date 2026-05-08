package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOrderUploadExtraLogisticsResponse struct {
	pop.PopBaseResponse
	UploadExtraLogisticsResponse *PddOrderUploadExtraLogisticsResponseUploadExtraLogisticsResponse `json:"upload_extra_logistics_response,omitempty"`
}

type PddOrderUploadExtraLogisticsResponseUploadExtraLogisticsResponse struct {
	Success *bool `json:"success,omitempty"`
}
