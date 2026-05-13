package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddWaybillGetRequest struct {
	pop.BaseRequest
	ParamWaybillCloudPrintApplyNewRequest *PddWaybillGetRequestParamWaybillCloudPrintApplyNewRequest `json:"param_waybill_cloud_print_apply_new_request,omitempty"`
}

func (r *PddWaybillGetRequest) GetType() string { return "pdd.waybill.get" }

func (r *PddWaybillGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "param_waybill_cloud_print_apply_new_request", r.ParamWaybillCloudPrintApplyNewRequest)
	return m
}

type PddWaybillGetRequestParamWaybillCloudPrintApplyNewRequest struct {
	NeedEncrypt *bool `json:"need_encrypt,omitempty"`
	Sender *PddWaybillGetRequestParamWaybillCloudPrintApplyNewRequestSender `json:"sender,omitempty"`
	TradeOrderInfoDtos []PddWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItem `json:"trade_order_info_dtos,omitempty"`
	WpCode *string `json:"wp_code,omitempty"`
}

type PddWaybillGetRequestParamWaybillCloudPrintApplyNewRequestSender struct {
	Address *PddWaybillGetRequestParamWaybillCloudPrintApplyNewRequestSenderAddress `json:"address,omitempty"`
	Mobile *string `json:"mobile,omitempty"`
	Name *string `json:"name,omitempty"`
	Phone *string `json:"phone,omitempty"`
}

type PddWaybillGetRequestParamWaybillCloudPrintApplyNewRequestSenderAddress struct {
	City *string `json:"city,omitempty"`
	Country *string `json:"country,omitempty"`
	Detail *string `json:"detail,omitempty"`
	District *string `json:"district,omitempty"`
	Province *string `json:"province,omitempty"`
	Town *string `json:"town,omitempty"`
}

type PddWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItem struct {
	LogisticsServices *string           `json:"logistics_services,omitempty"`
	NotifyExtendInfo  map[string]string `json:"notify_extend_info,omitempty"`
	ObjectId          *string           `json:"object_id,omitempty"`
	OrderInfo         *PddWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItemOrderInfo       `json:"order_info,omitempty"`
	PackageInfo       *PddWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItemPackageInfo     `json:"package_info,omitempty"`
	Recipient         *PddWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItemRecipient       `json:"recipient,omitempty"`
	TemplateUrl       *string           `json:"template_url,omitempty"`
	UserId            *int64            `json:"user_id,omitempty"`
}

type PddWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItemOrderInfo struct {
	OrderChannelsType *string `json:"order_channels_type,omitempty"`
	TradeOrderList []*string `json:"trade_order_list,omitempty"`
}

type PddWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItemPackageInfo struct {
	GoodsDescription *string `json:"goods_description,omitempty"`
	Id *string `json:"id,omitempty"`
	Items []PddWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItemPackageInfoItemsItem `json:"items,omitempty"`
	PackagingDescription *string `json:"packaging_description,omitempty"`
	TotalPackagesCount *int `json:"total_packages_count,omitempty"`
	Volume *int64 `json:"volume,omitempty"`
	Weight *int64 `json:"weight,omitempty"`
}

type PddWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItemPackageInfoItemsItem struct {
	Count *int `json:"count,omitempty"`
	Name *string `json:"name,omitempty"`
}

type PddWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItemRecipient struct {
	Address *PddWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItemRecipientAddress `json:"address,omitempty"`
	Mobile *string `json:"mobile,omitempty"`
	Name *string `json:"name,omitempty"`
	Phone *string `json:"phone,omitempty"`
}

type PddWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItemRecipientAddress struct {
	City *string `json:"city,omitempty"`
	Country *string `json:"country,omitempty"`
	Detail *string `json:"detail,omitempty"`
	District *string `json:"district,omitempty"`
	Province *string `json:"province,omitempty"`
	Town *string `json:"town,omitempty"`
}
