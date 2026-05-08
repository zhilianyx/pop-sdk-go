package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOrderUploadRelationLogisticsResponse struct {
	pop.PopBaseResponse
	UploadExtraLogisticsResponse *PddOrderUploadRelationLogisticsResponseUploadExtraLogisticsResponse `json:"upload_extra_logistics_response,omitempty"`
}

type PddOrderUploadRelationLogisticsResponseUploadExtraLogisticsResponse struct {
	Success *bool `json:"success,omitempty"`
}
