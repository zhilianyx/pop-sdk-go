package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddWaybillUpdateResponse struct {
	pop.PopBaseResponse
	PddWaybillUpdateResponse *PddWaybillUpdateResponseInnerPddWaybillUpdateResponse `json:"pdd_waybill_update_response,omitempty"`
}

type PddWaybillUpdateResponseInnerPddWaybillUpdateResponse struct {
	PrintData *string `json:"print_data,omitempty"`
	WaybillCode *string `json:"waybill_code,omitempty"`
}
