package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudWaybillGetRequest struct {
	pop.BaseRequest
	ParamWaybillCloudPrintApplyNewRequest *PddCloudWaybillGetRequestParamWaybillCloudPrintApplyNewRequest `json:"param_waybill_cloud_print_apply_new_request,omitempty"`
}

func (r *PddCloudWaybillGetRequest) GetType() string { return "pdd.cloud.waybill.get" }

func (r *PddCloudWaybillGetRequest) GetPlatform() int { return 1 }

func (r *PddCloudWaybillGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "param_waybill_cloud_print_apply_new_request", r.ParamWaybillCloudPrintApplyNewRequest)
	return m
}

type PddCloudWaybillGetRequestParamWaybillCloudPrintApplyNewRequest struct {
	ExtId *int64 `json:"ext_id,omitempty"`
	ExtendProps *string `json:"extendProps,omitempty"`
	NeedEncrypt *bool `json:"need_encrypt,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	Sender *PddCloudWaybillGetRequestParamWaybillCloudPrintApplyNewRequestSender `json:"sender,omitempty"`
	Token *string `json:"token,omitempty"`
	TradeOrderInfoDtos []PddCloudWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItem `json:"trade_order_info_dtos,omitempty"`
	WpCode *string `json:"wp_code,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
}

type PddCloudWaybillGetRequestParamWaybillCloudPrintApplyNewRequestSender struct {
	Address *PddCloudWaybillGetRequestParamWaybillCloudPrintApplyNewRequestSenderAddress `json:"address,omitempty"`
	Mobile *string `json:"mobile,omitempty"`
	Name *string `json:"name,omitempty"`
	Phone *string `json:"phone,omitempty"`
}

type PddCloudWaybillGetRequestParamWaybillCloudPrintApplyNewRequestSenderAddress struct {
	City *string `json:"city,omitempty"`
	Country *string `json:"country,omitempty"`
	Detail *string `json:"detail,omitempty"`
	District *string `json:"district,omitempty"`
	Province *string `json:"province,omitempty"`
	Town *string `json:"town,omitempty"`
}

type PddCloudWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItem struct {
	LogisticsServices *string `json:"logistics_services,omitempty"`
	ObjectId *string `json:"object_id,omitempty"`
	OrderInfo *PddCloudWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItemOrderInfo `json:"order_info,omitempty"`
	PackageInfo *PddCloudWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItemPackageInfo `json:"package_info,omitempty"`
	Recipient *PddCloudWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItemRecipient `json:"recipient,omitempty"`
	TemplateUrl *string `json:"template_url,omitempty"`
	UserId *string `json:"user_id,omitempty"`
}

type PddCloudWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItemOrderInfo struct {
	OrderChannelsType *string `json:"order_channels_type,omitempty"`
	TradeOrderList []*string `json:"trade_order_list,omitempty"`
}

type PddCloudWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItemPackageInfo struct {
	GoodsDescription *string `json:"goods_description,omitempty"`
	Id *string `json:"id,omitempty"`
	Items []PddCloudWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItemPackageInfoItemsItem `json:"items,omitempty"`
	PackagingDescription *string `json:"packaging_description,omitempty"`
	TotalPackagesCount *string `json:"total_packages_count,omitempty"`
	Volume *string `json:"volume,omitempty"`
	Weight *string `json:"weight,omitempty"`
}

type PddCloudWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItemPackageInfoItemsItem struct {
	Count *int `json:"count,omitempty"`
	Name *string `json:"name,omitempty"`
}

type PddCloudWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItemRecipient struct {
	Address *PddCloudWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItemRecipientAddress `json:"address,omitempty"`
	Mobile *string `json:"mobile,omitempty"`
	Name *string `json:"name,omitempty"`
	Phone *string `json:"phone,omitempty"`
}

type PddCloudWaybillGetRequestParamWaybillCloudPrintApplyNewRequestTradeOrderInfoDtosItemRecipientAddress struct {
	City *string `json:"city,omitempty"`
	Country *string `json:"country,omitempty"`
	Detail *string `json:"detail,omitempty"`
	District *string `json:"district,omitempty"`
	Province *string `json:"province,omitempty"`
	Town *string `json:"town,omitempty"`
}
