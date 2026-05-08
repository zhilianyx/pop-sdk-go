package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudPrintRequest struct {
	pop.BaseRequest
	CloudPrintRequest *PddCloudPrintRequestCloudPrintRequest `json:"cloud_print_request,omitempty"`
}

func (r *PddCloudPrintRequest) GetType() string { return "pdd.cloud.print" }

func (r *PddCloudPrintRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cloud_print_request", r.CloudPrintRequest)
	return m
}

type PddCloudPrintRequestCloudPrintRequest struct {
	PrintDataList []PddCloudPrintRequestCloudPrintRequestPrintDataListItem `json:"print_data_list,omitempty"`
	PrinterId *string `json:"printer_id,omitempty"`
	PrinterSetting *PddCloudPrintRequestCloudPrintRequestPrinterSetting `json:"printer_setting,omitempty"`
	ShareCode *string `json:"share_code,omitempty"`
}

type PddCloudPrintRequestCloudPrintRequestPrintDataListItem struct {
	CustomAreaPrintData *PddCloudPrintRequestCloudPrintRequestPrintDataListItemCustomAreaPrintData `json:"custom_area_print_data,omitempty"`
	WaybillPrinterData *PddCloudPrintRequestCloudPrintRequestPrintDataListItemWaybillPrinterData `json:"waybill_printer_data,omitempty"`
}

type PddCloudPrintRequestCloudPrintRequestPrintDataListItemCustomAreaPrintData struct {
	Data *string `json:"data,omitempty"`
	TemplateUrl *string `json:"template_url,omitempty"`
}

type PddCloudPrintRequestCloudPrintRequestPrintDataListItemWaybillPrinterData struct {
	AddData *string `json:"add_data,omitempty"`
	Data *string `json:"data,omitempty"`
	Encrypted *bool `json:"encrypted,omitempty"`
	Signature *string `json:"signature,omitempty"`
	TemplateUrl *string `json:"template_url,omitempty"`
	Ver *string `json:"ver,omitempty"`
}

type PddCloudPrintRequestCloudPrintRequestPrinterSetting struct {
	NeedBottomLogo *bool `json:"need_bottom_logo,omitempty"`
	NeedMiddleLogo *bool `json:"need_middle_logo,omitempty"`
	NeedTopLogo *bool `json:"need_top_logo,omitempty"`
	Orientation *string `json:"orientation,omitempty"`
}
