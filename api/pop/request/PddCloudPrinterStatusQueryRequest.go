package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudPrinterStatusQueryRequest struct {
	pop.BaseRequest
	CloudPrinterStatusQueryRequest *PddCloudPrinterStatusQueryRequestCloudPrinterStatusQueryRequest `json:"cloud_printer_status_query_request,omitempty"`
}

func (r *PddCloudPrinterStatusQueryRequest) GetType() string { return "pdd.cloud.printer.status.query" }

func (r *PddCloudPrinterStatusQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cloud_printer_status_query_request", r.CloudPrinterStatusQueryRequest)
	return m
}

type PddCloudPrinterStatusQueryRequestCloudPrinterStatusQueryRequest struct {
	PrinterId *string `json:"printer_id,omitempty"`
	ShareCode *string `json:"share_code,omitempty"`
}
