package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddWaybillGetResponse struct {
	pop.PopBaseResponse
	PddWaybillGetResponse *PddWaybillGetResponseInnerPddWaybillGetResponse `json:"pdd_waybill_get_response,omitempty"`
}

type PddWaybillGetResponseInnerPddWaybillGetResponse struct {
	Modules []PddWaybillGetResponseInnerPddWaybillGetResponseModulesItem `json:"modules,omitempty"`
}

type PddWaybillGetResponseInnerPddWaybillGetResponseModulesItem struct {
	ObjectId *string `json:"object_id,omitempty"`
	ParentWaybillCode *string `json:"parent_waybill_code,omitempty"`
	PrintData *string `json:"print_data,omitempty"`
	WaybillCode *string `json:"waybill_code,omitempty"`
}
