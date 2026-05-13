package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddCloudWaybillGetResponse struct {
	pop.PopBaseResponse
	PddWaybillGetResponse *PddCloudWaybillGetResponsePddWaybillGetResponse `json:"pdd_waybill_get_response,omitempty"`
}

type PddCloudWaybillGetResponsePddWaybillGetResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	IsSuccess *bool `json:"is_success,omitempty"`
	Modules []PddCloudWaybillGetResponsePddWaybillGetResponseModulesItem `json:"modules,omitempty"`
	SubCode *int `json:"sub_code,omitempty"`
	SubMsg *string `json:"sub_msg,omitempty"`
}

type PddCloudWaybillGetResponsePddWaybillGetResponseModulesItem struct {
	ObjectId *string `json:"object_id,omitempty"`
	ParentWaybillCode *string `json:"parent_waybill_code,omitempty"`
	PrintData *string `json:"print_data,omitempty"`
	WaybillCode *string `json:"waybill_code,omitempty"`
}
