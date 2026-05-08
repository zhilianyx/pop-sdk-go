package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudPrinterBindRequest struct {
	pop.BaseRequest
	CloudPrinterBindRequest *PddCloudPrinterBindRequestCloudPrinterBindRequest `json:"cloud_printer_bind_request,omitempty"`
}

func (r *PddCloudPrinterBindRequest) GetType() string { return "pdd.cloud.printer.bind" }

func (r *PddCloudPrinterBindRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cloud_printer_bind_request", r.CloudPrinterBindRequest)
	return m
}

type PddCloudPrinterBindRequestCloudPrinterBindRequest struct {
	PrinterId *string `json:"printer_id,omitempty"`
	VerifyCode *string `json:"verify_code,omitempty"`
}
