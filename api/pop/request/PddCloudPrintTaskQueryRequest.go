package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudPrintTaskQueryRequest struct {
	pop.BaseRequest
	CloudPrintTaskQuery *PddCloudPrintTaskQueryRequestCloudPrintTaskQuery `json:"cloud_print_task_query,omitempty"`
}

func (r *PddCloudPrintTaskQueryRequest) GetType() string { return "pdd.cloud.print.task.query" }

func (r *PddCloudPrintTaskQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cloud_print_task_query", r.CloudPrintTaskQuery)
	return m
}

type PddCloudPrintTaskQueryRequestCloudPrintTaskQuery struct {
	PrintSequenceList []*int `json:"print_sequence_list,omitempty"`
	PrintTaskId *string `json:"print_task_id,omitempty"`
	PrinterId *string `json:"printer_id,omitempty"`
	ShareCode *string `json:"share_code,omitempty"`
}
