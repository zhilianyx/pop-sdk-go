package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddFdsWaybillGetResponse struct {
	pop.PopBaseResponse
	PddFdsWaybillGetResponse *PddFdsWaybillGetResponseInnerPddFdsWaybillGetResponse `json:"pdd_fds_waybill_get_response,omitempty"`
}

type PddFdsWaybillGetResponseInnerPddFdsWaybillGetResponse struct {
	Modules []PddFdsWaybillGetResponseInnerPddFdsWaybillGetResponseModulesItem `json:"modules,omitempty"`
}

type PddFdsWaybillGetResponseInnerPddFdsWaybillGetResponseModulesItem struct {
	ObjectId *string `json:"object_id,omitempty"`
	ParentWaybillCode *string `json:"parent_waybill_code,omitempty"`
	PrintData *string `json:"print_data,omitempty"`
	WaybillCode *string `json:"waybill_code,omitempty"`
}
