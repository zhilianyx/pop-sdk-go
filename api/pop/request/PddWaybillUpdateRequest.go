package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddWaybillUpdateRequest struct {
	pop.BaseRequest
	ParamWaybillCloudPrintUpdateRequest *PddWaybillUpdateRequestParamWaybillCloudPrintUpdateRequest `json:"param_waybill_cloud_print_update_request,omitempty"`
}

func (r *PddWaybillUpdateRequest) GetType() string { return "pdd.waybill.update" }

func (r *PddWaybillUpdateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "param_waybill_cloud_print_update_request", r.ParamWaybillCloudPrintUpdateRequest)
	return m
}

type PddWaybillUpdateRequestParamWaybillCloudPrintUpdateRequest struct {
	ObjectId *string `json:"object_id,omitempty"`
	PackageInfo *PddWaybillUpdateRequestParamWaybillCloudPrintUpdateRequestPackageInfo `json:"package_info,omitempty"`
	Recipient *PddWaybillUpdateRequestParamWaybillCloudPrintUpdateRequestRecipient `json:"recipient,omitempty"`
	Sender *PddWaybillUpdateRequestParamWaybillCloudPrintUpdateRequestSender `json:"sender,omitempty"`
	TemplateUrl *string `json:"template_url,omitempty"`
	WaybillCode *string `json:"waybill_code,omitempty"`
	WpCode *string `json:"wp_code,omitempty"`
}

type PddWaybillUpdateRequestParamWaybillCloudPrintUpdateRequestPackageInfo struct {
	Items []PddWaybillUpdateRequestParamWaybillCloudPrintUpdateRequestPackageInfoItemsItem `json:"items,omitempty"`
	Volume *int `json:"volume,omitempty"`
	Weight *int `json:"weight,omitempty"`
}

type PddWaybillUpdateRequestParamWaybillCloudPrintUpdateRequestPackageInfoItemsItem struct {
	Count *int `json:"count,omitempty"`
	Name *string `json:"name,omitempty"`
}

type PddWaybillUpdateRequestParamWaybillCloudPrintUpdateRequestRecipient struct {
	Address *PddWaybillUpdateRequestParamWaybillCloudPrintUpdateRequestRecipientAddress `json:"address,omitempty"`
	Mobile *string `json:"mobile,omitempty"`
	Name *string `json:"name,omitempty"`
	Phone *string `json:"phone,omitempty"`
}

type PddWaybillUpdateRequestParamWaybillCloudPrintUpdateRequestRecipientAddress struct {
	City *string `json:"city,omitempty"`
	Country *string `json:"country,omitempty"`
	Detail *string `json:"detail,omitempty"`
	District *string `json:"district,omitempty"`
	Province *string `json:"province,omitempty"`
	Town *string `json:"town,omitempty"`
}

type PddWaybillUpdateRequestParamWaybillCloudPrintUpdateRequestSender struct {
	Mobile *string `json:"mobile,omitempty"`
	Name *string `json:"name,omitempty"`
	Phone *string `json:"phone,omitempty"`
}
