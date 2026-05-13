package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddWaybillQueryByWaybillcodeResponse struct {
	pop.PopBaseResponse
	PddWaybillQueryByWaybillcodeResponse *PddWaybillQueryByWaybillcodeResponseInnerPddWaybillQueryByWaybillcodeResponse `json:"pdd_waybill_query_by_waybillcode_response,omitempty"`
}

type PddWaybillQueryByWaybillcodeResponseInnerPddWaybillQueryByWaybillcodeResponse struct {
	Modules []PddWaybillQueryByWaybillcodeResponseInnerPddWaybillQueryByWaybillcodeResponseModulesItem `json:"modules,omitempty"`
}

type PddWaybillQueryByWaybillcodeResponseInnerPddWaybillQueryByWaybillcodeResponseModulesItem struct {
	WaybillCloudPrintResponse *PddWaybillQueryByWaybillcodeResponseInnerPddWaybillQueryByWaybillcodeResponseModulesItemWaybillCloudPrintResponse `json:"waybill_cloud_print_response,omitempty"`
}

type PddWaybillQueryByWaybillcodeResponseInnerPddWaybillQueryByWaybillcodeResponseModulesItemWaybillCloudPrintResponse struct {
	ObjectId *string `json:"object_id,omitempty"`
	PrintData *string `json:"print_data,omitempty"`
	WaybillCode *string `json:"waybill_code,omitempty"`
}
