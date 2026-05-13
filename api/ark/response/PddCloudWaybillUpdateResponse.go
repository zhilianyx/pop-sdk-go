package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddCloudWaybillUpdateResponse struct {
	pop.PopBaseResponse
	PddWaybillUpdateResponse *PddCloudWaybillUpdateResponsePddWaybillUpdateResponse `json:"pdd_waybill_update_response,omitempty"`
}

type PddCloudWaybillUpdateResponsePddWaybillUpdateResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	IsSuccess *bool `json:"is_success,omitempty"`
	PrintData *string `json:"print_data,omitempty"`
	SubCode *int `json:"sub_code,omitempty"`
	SubMsg *string `json:"sub_msg,omitempty"`
	WaybillCode *string `json:"waybill_code,omitempty"`
}
