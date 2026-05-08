package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttPurchaseOrderListResponse struct {
	pop.PopBaseResponse
	KttPurchaseOrderResponse *PddKttPurchaseOrderListResponseKttPurchaseOrderResponse `json:"ktt_purchase_order_response,omitempty"`
}

type PddKttPurchaseOrderListResponseKttPurchaseOrderResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKttPurchaseOrderListResponseKttPurchaseOrderResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKttPurchaseOrderListResponseKttPurchaseOrderResponseResult struct {
	OrderList []PddKttPurchaseOrderListResponseKttPurchaseOrderResponseResultOrderListItem `json:"order_list,omitempty"`
	TotalCount *int64 `json:"total_count,omitempty"`
}

type PddKttPurchaseOrderListResponseKttPurchaseOrderResponseResultOrderListItem struct {
	ActivityNo *string `json:"activity_no,omitempty"`
	ActivityTitle *string `json:"activity_title,omitempty"`
	AfterSalesStatus *int `json:"after_sales_status,omitempty"`
	BusinessNote *string `json:"business_note,omitempty"`
	BuyerMemo *string `json:"buyer_memo,omitempty"`
	CancelStatus *int `json:"cancel_status,omitempty"`
	CreateTime *int64 `json:"create_time,omitempty"`
	CustomItemList []PddKttPurchaseOrderListResponseKttPurchaseOrderResponseResultOrderListItemCustomItemListItem `json:"custom_item_list,omitempty"`
	GiftOrderList []PddKttPurchaseOrderListResponseKttPurchaseOrderResponseResultOrderListItemGiftOrderListItem `json:"gift_order_list,omitempty"`
	LogisticsList []PddKttPurchaseOrderListResponseKttPurchaseOrderResponseResultOrderListItemLogisticsListItem `json:"logistics_list,omitempty"`
	NickName *string `json:"nick_name,omitempty"`
	OrderAmount *int64 `json:"order_amount,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	ParticipateNo *int `json:"participate_no,omitempty"`
	PayStatus *int `json:"pay_status,omitempty"`
	PayTime *int64 `json:"pay_time,omitempty"`
	ReceiverAddressCity *string `json:"receiver_address_city,omitempty"`
	ReceiverAddressDetail *string `json:"receiver_address_detail,omitempty"`
	ReceiverAddressDistrict *string `json:"receiver_address_district,omitempty"`
	ReceiverAddressProvince *string `json:"receiver_address_province,omitempty"`
	ReceiverMobile *string `json:"receiver_mobile,omitempty"`
	ReceiverName *string `json:"receiver_name,omitempty"`
	RefundAmount *int64 `json:"refund_amount,omitempty"`
	ShippingAmount *int64 `json:"shipping_amount,omitempty"`
	ShippingStatus *int `json:"shipping_status,omitempty"`
	SubOrderList []PddKttPurchaseOrderListResponseKttPurchaseOrderResponseResultOrderListItemSubOrderListItem `json:"sub_order_list,omitempty"`
	SupplierRemark *string `json:"supplier_remark,omitempty"`
	SupplyNickName *string `json:"supply_nick_name,omitempty"`
	SupplyNickNameRemark *string `json:"supply_nick_name_remark,omitempty"`
	UpdatedAt *int64 `json:"updated_at,omitempty"`
}

type PddKttPurchaseOrderListResponseKttPurchaseOrderResponseResultOrderListItemCustomItemListItem struct {
	Name *string `json:"name,omitempty"`
	Value *string `json:"value,omitempty"`
}

type PddKttPurchaseOrderListResponseKttPurchaseOrderResponseResultOrderListItemGiftOrderListItem struct {
	ExternalSkuId *string `json:"external_sku_id,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsNumber *int `json:"goods_number,omitempty"`
	HostSubOrderSn *string `json:"host_sub_order_sn,omitempty"`
}

type PddKttPurchaseOrderListResponseKttPurchaseOrderResponseResultOrderListItemLogisticsListItem struct {
	ShippingCompany *string `json:"shipping_company,omitempty"`
	ShippingNo *string `json:"shipping_no,omitempty"`
	SubOrderSnList []*string `json:"sub_order_sn_list,omitempty"`
}

type PddKttPurchaseOrderListResponseKttPurchaseOrderResponseResultOrderListItemSubOrderListItem struct {
	AlreadyCancelNumber *int `json:"already_cancel_number,omitempty"`
	CancelStatus *int `json:"cancel_status,omitempty"`
	ExternalSkuId *string `json:"external_sku_id,omitempty"`
	GoodsAmount *int64 `json:"goods_amount,omitempty"`
	GoodsCostPrice *int64 `json:"goods_cost_price,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsNumber *int `json:"goods_number,omitempty"`
	GoodsPrice *int64 `json:"goods_price,omitempty"`
	GoodsSpecification *string `json:"goods_specification,omitempty"`
	RefundAmount *int64 `json:"refund_amount,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	SubOrderSn *string `json:"sub_order_sn,omitempty"`
}
