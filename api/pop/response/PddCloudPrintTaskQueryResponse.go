package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudPrintTaskQueryResponse struct {
	pop.PopBaseResponse
	Response *PddCloudPrintTaskQueryResponseResponse `json:"response,omitempty"`
}

type PddCloudPrintTaskQueryResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddCloudPrintTaskQueryResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddCloudPrintTaskQueryResponseResponseResult struct {
	CloudPrintTaskResultList []PddCloudPrintTaskQueryResponseResponseResultCloudPrintTaskResultListItem `json:"cloud_print_task_result_list,omitempty"`
}

type PddCloudPrintTaskQueryResponseResponseResultCloudPrintTaskResultListItem struct {
	FailReason *string `json:"fail_reason,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	PrintSequence *int `json:"print_sequence,omitempty"`
	PrintStatus *int `json:"print_status,omitempty"`
	PrintTaskId *string `json:"print_task_id,omitempty"`
	PushedToPrinter *bool `json:"pushed_to_printer,omitempty"`
	ShipCode *string `json:"ship_code,omitempty"`
	WaybillCode *string `json:"waybill_code,omitempty"`
}
