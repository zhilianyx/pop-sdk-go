package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudPrintResponse struct {
	pop.PopBaseResponse
	CloudPrintResponse *PddCloudPrintResponseCloudPrintResponse `json:"cloud_print_response,omitempty"`
}

type PddCloudPrintResponseCloudPrintResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddCloudPrintResponseCloudPrintResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddCloudPrintResponseCloudPrintResponseResult struct {
	PrintResultList []PddCloudPrintResponseCloudPrintResponseResultPrintResultListItem `json:"print_result_list,omitempty"`
}

type PddCloudPrintResponseCloudPrintResponseResultPrintResultListItem struct {
	FailReason *string `json:"fail_reason,omitempty"`
	PrintSequence *int64 `json:"print_sequence,omitempty"`
	PrintTaskId *string `json:"print_task_id,omitempty"`
	Result *bool `json:"result,omitempty"`
}
