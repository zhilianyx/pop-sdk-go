package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttIncrementOrderQueryResponse struct {
	pop.PopBaseResponse
	KttIncrementOrderQueryResponse *PddKttIncrementOrderQueryResponseKttIncrementOrderQueryResponse `json:"ktt_increment_order_query_response,omitempty"`
}

type PddKttIncrementOrderQueryResponseKttIncrementOrderQueryResponse struct {
	OrderList []PddKttIncrementOrderQueryResponseKttIncrementOrderQueryResponseOrderListItem `json:"order_list,omitempty"`
	TotalCount *int64 `json:"total_count,omitempty"`
}

type PddKttIncrementOrderQueryResponseKttIncrementOrderQueryResponseOrderListItem struct {
	ActivityNo *string `json:"activity_no,omitempty"`
	ActivityTitle *string `json:"activity_title,omitempty"`
	AfterSalesStatus *int `json:"after_sales_status,omitempty"`
	BusinessNote *string `json:"business_note,omitempty"`
	BuyerMemo *string `json:"buyer_memo,omitempty"`
	BuyerRemark *string `json:"buyer_remark,omitempty"`
	CancelStatus *int `json:"cancel_status,omitempty"`
	ConfirmAt *int64 `json:"confirm_at,omitempty"`
	CustomItemList []PddKttIncrementOrderQueryResponseKttIncrementOrderQueryResponseOrderListItemCustomItemListItem `json:"custom_item_list,omitempty"`
	DiscountAmount *int64 `json:"discount_amount,omitempty"`
	ExternalEventSn *string `json:"external_event_sn,omitempty"`
	GiftOrderList []PddKttIncrementOrderQueryResponseKttIncrementOrderQueryResponseOrderListItemGiftOrderListItem `json:"gift_order_list,omitempty"`
	HelpSellNickname *string `json:"help_sell_nickname,omitempty"`
	HelpSellOpenId *string `json:"help_sell_open_id,omitempty"`
	InnerTransactionId *string `json:"inner_transaction_id,omitempty"`
	IsSupplier *bool `json:"is_supplier,omitempty"`
	LogisticsList []PddKttIncrementOrderQueryResponseKttIncrementOrderQueryResponseOrderListItemLogisticsListItem `json:"logistics_list,omitempty"`
	LogisticsType *int `json:"logistics_type,omitempty"`
	MallActivityType *int `json:"mall_activity_type,omitempty"`
	NickName *string `json:"nick_name,omitempty"`
	OpenId *string `json:"open_id,omitempty"`
	OrderAmount *int64 `json:"order_amount,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	ParticipateNo *int `json:"participate_no,omitempty"`
	PlatformDiscountAmount *int64 `json:"platform_discount_amount,omitempty"`
	ReceiverAddressCity *string `json:"receiver_address_city,omitempty"`
	ReceiverAddressDetail *string `json:"receiver_address_detail,omitempty"`
	ReceiverAddressDistrict *string `json:"receiver_address_district,omitempty"`
	ReceiverAddressProvince *string `json:"receiver_address_province,omitempty"`
	ReceiverMobile *string `json:"receiver_mobile,omitempty"`
	ReceiverName *string `json:"receiver_name,omitempty"`
	RefundShippingAmount *int64 `json:"refund_shipping_amount,omitempty"`
	RefundableShippingAmount *int64 `json:"refundable_shipping_amount,omitempty"`
	SecretRemark *string `json:"secret_remark,omitempty"`
	SelfPickSiteNo *string `json:"self_pick_site_no,omitempty"`
	SelfPickUpAddress *string `json:"self_pick_up_address,omitempty"`
	SelfPickUpContactMobile *string `json:"self_pick_up_contact_mobile,omitempty"`
	SelfPickUpContactName *string `json:"self_pick_up_contact_name,omitempty"`
	SelfPickUpSiteName *string `json:"self_pick_up_site_name,omitempty"`
	ServiceAmount *int64 `json:"service_amount,omitempty"`
	ShippingAmount *int64 `json:"shipping_amount,omitempty"`
	ShippingStatus *int `json:"shipping_status,omitempty"`
	SubActivityType *int `json:"sub_activity_type,omitempty"`
	SubOrderList []PddKttIncrementOrderQueryResponseKttIncrementOrderQueryResponseOrderListItemSubOrderListItem `json:"sub_order_list,omitempty"`
	SupplyActivityNo *string `json:"supply_activity_no,omitempty"`
	SupplyParticipateNo *int `json:"supply_participate_no,omitempty"`
	TheoreticalRefundAmount *int64 `json:"theoretical_refund_amount,omitempty"`
	TransactionId *string `json:"transaction_id,omitempty"`
	UpdatedAt *int64 `json:"updated_at,omitempty"`
	VerificationStatus *int `json:"verification_status,omitempty"`
}

type PddKttIncrementOrderQueryResponseKttIncrementOrderQueryResponseOrderListItemCustomItemListItem struct {
	Name *string `json:"name,omitempty"`
	Value *string `json:"value,omitempty"`
}

type PddKttIncrementOrderQueryResponseKttIncrementOrderQueryResponseOrderListItemGiftOrderListItem struct {
	ExternalSkuId *string `json:"external_sku_id,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsNumber *int `json:"goods_number,omitempty"`
	HostSubOrderSn *string `json:"host_sub_order_sn,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	ThumbUrl *string `json:"thumb_url,omitempty"`
}

type PddKttIncrementOrderQueryResponseKttIncrementOrderQueryResponseOrderListItemLogisticsListItem struct {
	ShippingCompany *string `json:"shipping_company,omitempty"`
	ShippingNo *string `json:"shipping_no,omitempty"`
	SubOrderSnList []*string `json:"sub_order_sn_list,omitempty"`
}

type PddKttIncrementOrderQueryResponseKttIncrementOrderQueryResponseOrderListItemSubOrderListItem struct {
	AlreadyCancelNumber *int `json:"already_cancel_number,omitempty"`
	CancelStatus *int `json:"cancel_status,omitempty"`
	CategoryName *string `json:"category_name,omitempty"`
	ExternalSkuId *string `json:"external_sku_id,omitempty"`
	GoodsAmount *int64 `json:"goods_amount,omitempty"`
	GoodsCommissionAmount *int64 `json:"goods_commission_amount,omitempty"`
	GoodsCostPrice *int64 `json:"goods_cost_price,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsNumber *int `json:"goods_number,omitempty"`
	GoodsPrice *int64 `json:"goods_price,omitempty"`
	GoodsPurchasePrice *int64 `json:"goods_purchase_price,omitempty"`
	GoodsSpecification *string `json:"goods_specification,omitempty"`
	HelpSellAmount *int64 `json:"help_sell_amount,omitempty"`
	IsSupplier *bool `json:"is_supplier,omitempty"`
	MerchantDiscountAmount *int64 `json:"merchant_discount_amount,omitempty"`
	NeedVerificationNumber *int `json:"need_verification_number,omitempty"`
	RealGoodsAmount *int64 `json:"real_goods_amount,omitempty"`
	RefundGoodsAmount *int64 `json:"refund_goods_amount,omitempty"`
	RefundableGoodsAmount *int64 `json:"refundable_goods_amount,omitempty"`
	ShippingStatus *int `json:"shipping_status,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	SubOrderSn *string `json:"sub_order_sn,omitempty"`
	TheoreticallyRefundAmount *int64 `json:"theoretically_refund_amount,omitempty"`
	ThumbUrl *string `json:"thumb_url,omitempty"`
	VerificationNumber *int `json:"verification_number,omitempty"`
	VoucherList []PddKttIncrementOrderQueryResponseKttIncrementOrderQueryResponseOrderListItemSubOrderListItemVoucherListItem `json:"voucher_list,omitempty"`
}

type PddKttIncrementOrderQueryResponseKttIncrementOrderQueryResponseOrderListItemSubOrderListItemVoucherListItem struct {
	ExpireDate *string `json:"expire_date,omitempty"`
	RefundTimes *int `json:"refund_times,omitempty"`
	ValidVerificationTimes *int `json:"valid_verification_times,omitempty"`
	VerifiedTimes *int `json:"verified_times,omitempty"`
	VoucherId *string `json:"voucher_id,omitempty"`
	VoucherSn *string `json:"voucher_sn,omitempty"`
}
