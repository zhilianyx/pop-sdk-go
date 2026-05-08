package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudPrinterSettingRequest struct {
	pop.BaseRequest
	Request *PddCloudPrinterSettingRequestRequest `json:"request,omitempty"`
}

func (r *PddCloudPrinterSettingRequest) GetType() string { return "pdd.cloud.printer.setting" }

func (r *PddCloudPrinterSettingRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddCloudPrinterSettingRequestRequest struct {
	Density *int `json:"density,omitempty"`
	PrinterId *string `json:"printer_id,omitempty"`
	ShareCode *string `json:"share_code,omitempty"`
}
