package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudWaybillUpdateRequest struct {
	pop.BaseRequest
	WaybillCloudPrintUpdateRequest *PddCloudWaybillUpdateRequestWaybillCloudPrintUpdateRequest `json:"waybill_cloud_print_update_request,omitempty"`
}

func (r *PddCloudWaybillUpdateRequest) GetType() string { return "pdd.cloud.waybill.update" }

func (r *PddCloudWaybillUpdateRequest) GetPlatform() int { return 1 }

func (r *PddCloudWaybillUpdateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "waybill_cloud_print_update_request", r.WaybillCloudPrintUpdateRequest)
	return m
}

type PddCloudWaybillUpdateRequestWaybillCloudPrintUpdateRequest struct {
	ExtFields *string `json:"ext_fields,omitempty"`
	ExtId *int64 `json:"ext_id,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	ObjectId *string `json:"object_id,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	PackageInfo *PddCloudWaybillUpdateRequestWaybillCloudPrintUpdateRequestPackageInfo `json:"package_info,omitempty"`
	Recipient *PddCloudWaybillUpdateRequestWaybillCloudPrintUpdateRequestRecipient `json:"recipient,omitempty"`
	Sender *PddCloudWaybillUpdateRequestWaybillCloudPrintUpdateRequestSender `json:"sender,omitempty"`
	TemplateUrl *string `json:"template_url,omitempty"`
	Token *string `json:"token,omitempty"`
	WaybillCode *string `json:"waybill_code,omitempty"`
	WpCode *string `json:"wp_code,omitempty"`
}

type PddCloudWaybillUpdateRequestWaybillCloudPrintUpdateRequestPackageInfo struct {
	Items []PddCloudWaybillUpdateRequestWaybillCloudPrintUpdateRequestPackageInfoItemsItem `json:"items,omitempty"`
	Volume *int64 `json:"volume,omitempty"`
	Weight *int64 `json:"weight,omitempty"`
}

type PddCloudWaybillUpdateRequestWaybillCloudPrintUpdateRequestPackageInfoItemsItem struct {
	Count *int `json:"count,omitempty"`
	ExtJson *string `json:"ext_json,omitempty"`
	Name *string `json:"name,omitempty"`
}

type PddCloudWaybillUpdateRequestWaybillCloudPrintUpdateRequestRecipient struct {
	Address *PddCloudWaybillUpdateRequestWaybillCloudPrintUpdateRequestRecipientAddress `json:"address,omitempty"`
	Mobile *string `json:"mobile,omitempty"`
	Name *string `json:"name,omitempty"`
	Phone *string `json:"phone,omitempty"`
}

type PddCloudWaybillUpdateRequestWaybillCloudPrintUpdateRequestRecipientAddress struct {
	City *string `json:"city,omitempty"`
	Country *string `json:"country,omitempty"`
	Detail *string `json:"detail,omitempty"`
	District *string `json:"district,omitempty"`
	Province *string `json:"province,omitempty"`
	Town *string `json:"town,omitempty"`
}

type PddCloudWaybillUpdateRequestWaybillCloudPrintUpdateRequestSender struct {
	Mobile *string `json:"mobile,omitempty"`
	Name *string `json:"name,omitempty"`
	Phone *string `json:"phone,omitempty"`
}
