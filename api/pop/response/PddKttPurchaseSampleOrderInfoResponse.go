package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttPurchaseSampleOrderInfoResponse struct {
	pop.PopBaseResponse
	Response *PddKttPurchaseSampleOrderInfoResponseResponse `json:"response,omitempty"`
}

type PddKttPurchaseSampleOrderInfoResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKttPurchaseSampleOrderInfoResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKttPurchaseSampleOrderInfoResponseResponseResult struct {
	ActivityUserInfo *PddKttPurchaseSampleOrderInfoResponseResponseResultActivityUserInfo `json:"activity_user_info,omitempty"`
	AddressInfo *PddKttPurchaseSampleOrderInfoResponseResponseResultAddressInfo `json:"address_info,omitempty"`
	AfterSaleInfo *PddKttPurchaseSampleOrderInfoResponseResponseResultAfterSaleInfo `json:"after_sale_info,omitempty"`
	CanApplyRefund *bool `json:"can_apply_refund,omitempty"`
	HasAfterSales *bool `json:"has_after_sales,omitempty"`
	OrderItemList []PddKttPurchaseSampleOrderInfoResponseResponseResultOrderItemListItem `json:"order_item_list,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	OrderStatus *int `json:"order_status,omitempty"`
	PayAt *string `json:"pay_at,omitempty"`
	Remark *string `json:"remark,omitempty"`
	ShippingStatus *int `json:"shipping_status,omitempty"`
	TotalGoodsAmount *int64 `json:"total_goods_amount,omitempty"`
	TotalGoodsNumber *int `json:"total_goods_number,omitempty"`
	TotalOrderAmount *int64 `json:"total_order_amount,omitempty"`
	TraceInfoList []PddKttPurchaseSampleOrderInfoResponseResponseResultTraceInfoListItem `json:"trace_info_list,omitempty"`
	CreatedAt *int64 `json:"created_at,omitempty"`
	UpdatedAt *int64 `json:"updated_at,omitempty"`
}

type PddKttPurchaseSampleOrderInfoResponseResponseResultActivityUserInfo struct {
	Avatar *string `json:"avatar,omitempty"`
	NickName *string `json:"nick_name,omitempty"`
	Remark *string `json:"remark,omitempty"`
}

type PddKttPurchaseSampleOrderInfoResponseResponseResultAddressInfo struct {
	CityName *string `json:"city_name,omitempty"`
	DistrictName *string `json:"district_name,omitempty"`
	Mobile *string `json:"mobile,omitempty"`
	ProvinceName *string `json:"province_name,omitempty"`
	ReceiveName *string `json:"receive_name,omitempty"`
	ShippingAddress *string `json:"shipping_address,omitempty"`
}

type PddKttPurchaseSampleOrderInfoResponseResponseResultAfterSaleInfo struct {
	IsAllCanceled *bool `json:"is_all_canceled,omitempty"`
	IsAllRefund *bool `json:"is_all_refund,omitempty"`
	LatestRefundSuccessAt *string `json:"latest_refund_success_at,omitempty"`
	LatestStatus *int `json:"latest_status,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	RefundAmount *int64 `json:"refund_amount,omitempty"`
	RefundGoodsAmount *int64 `json:"refund_goods_amount,omitempty"`
	RefundShippingAmount *int64 `json:"refund_shipping_amount,omitempty"`
	RefundingAmount *int64 `json:"refunding_amount,omitempty"`
	SupplierCancelNumber *int `json:"supplier_cancel_number,omitempty"`
}

type PddKttPurchaseSampleOrderInfoResponseResponseResultOrderItemListItem struct {
	GoodsAmount *int64 `json:"goods_amount,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsNumber *int `json:"goods_number,omitempty"`
	GoodsPrice *int64 `json:"goods_price,omitempty"`
	GoodsThumbUrl *string `json:"goods_thumb_url,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	SpecList []PddKttPurchaseSampleOrderInfoResponseResponseResultOrderItemListItemSpecListItem `json:"spec_list,omitempty"`
}

type PddKttPurchaseSampleOrderInfoResponseResponseResultOrderItemListItemSpecListItem struct {
	Name *string `json:"name,omitempty"`
	ParentName *string `json:"parent_name,omitempty"`
}

type PddKttPurchaseSampleOrderInfoResponseResponseResultTraceInfoListItem struct {
	ShippingCompany *string `json:"shipping_company,omitempty"`
	TrackNo *string `json:"track_no,omitempty"`
}
