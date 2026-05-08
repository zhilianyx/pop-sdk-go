package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddFdsWaybillGetRequest struct {
	pop.BaseRequest
	ParamFdsWaybillGetRequest *PddFdsWaybillGetRequestParamFdsWaybillGetRequest `json:"param_fds_waybill_get_request,omitempty"`
}

func (r *PddFdsWaybillGetRequest) GetType() string { return "pdd.fds.waybill.get" }

func (r *PddFdsWaybillGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "param_fds_waybill_get_request", r.ParamFdsWaybillGetRequest)
	return m
}

type PddFdsWaybillGetRequestParamFdsWaybillGetRequest struct {
	Sender *PddFdsWaybillGetRequestParamFdsWaybillGetRequestSender `json:"sender,omitempty"`
	TradeOrderInfoDtos []PddFdsWaybillGetRequestParamFdsWaybillGetRequestTradeOrderInfoDtosItem `json:"trade_order_info_dtos,omitempty"`
	WpCode *string `json:"wp_code,omitempty"`
}

type PddFdsWaybillGetRequestParamFdsWaybillGetRequestSender struct {
	Address *PddFdsWaybillGetRequestParamFdsWaybillGetRequestSenderAddress `json:"address,omitempty"`
	Mobile *string `json:"mobile,omitempty"`
	Name *string `json:"name,omitempty"`
	Phone *string `json:"phone,omitempty"`
}

type PddFdsWaybillGetRequestParamFdsWaybillGetRequestSenderAddress struct {
	City *string `json:"city,omitempty"`
	Country *string `json:"country,omitempty"`
	Detail *string `json:"detail,omitempty"`
	District *string `json:"district,omitempty"`
	Province *string `json:"province,omitempty"`
	Town *string `json:"town,omitempty"`
}

type PddFdsWaybillGetRequestParamFdsWaybillGetRequestTradeOrderInfoDtosItem struct {
	LogisticsServices *string `json:"logistics_services,omitempty"`
	ObjectId *string `json:"object_id,omitempty"`
	OrderInfo *PddFdsWaybillGetRequestParamFdsWaybillGetRequestTradeOrderInfoDtosItemOrderInfo `json:"order_info,omitempty"`
	PackageInfo *PddFdsWaybillGetRequestParamFdsWaybillGetRequestTradeOrderInfoDtosItemPackageInfo `json:"package_info,omitempty"`
	TemplateUrl *string `json:"template_url,omitempty"`
	UserId *int64 `json:"user_id,omitempty"`
}

type PddFdsWaybillGetRequestParamFdsWaybillGetRequestTradeOrderInfoDtosItemOrderInfo struct {
	OrderChannelsType *string `json:"order_channels_type,omitempty"`
	TradeOrderList []PddFdsWaybillGetRequestParamFdsWaybillGetRequestTradeOrderInfoDtosItemOrderInfoTradeOrderListItem `json:"trade_order_list,omitempty"`
}

type PddFdsWaybillGetRequestParamFdsWaybillGetRequestTradeOrderInfoDtosItemOrderInfoTradeOrderListItem struct {
	MallMaskId *string `json:"mall_mask_id,omitempty"`
	OrderMaskSn *string `json:"order_mask_sn,omitempty"`
}

type PddFdsWaybillGetRequestParamFdsWaybillGetRequestTradeOrderInfoDtosItemPackageInfo struct {
	GoodsDescription *string `json:"goods_description,omitempty"`
	Id *string `json:"id,omitempty"`
	Items []PddFdsWaybillGetRequestParamFdsWaybillGetRequestTradeOrderInfoDtosItemPackageInfoItemsItem `json:"items,omitempty"`
	PackagingDescription *string `json:"packaging_description,omitempty"`
	TotalPackagesCount *string `json:"total_packages_count,omitempty"`
	Volume *int `json:"volume,omitempty"`
	Weight *int `json:"weight,omitempty"`
}

type PddFdsWaybillGetRequestParamFdsWaybillGetRequestTradeOrderInfoDtosItemPackageInfoItemsItem struct {
	Count *int `json:"count,omitempty"`
	Name *string `json:"name,omitempty"`
}
