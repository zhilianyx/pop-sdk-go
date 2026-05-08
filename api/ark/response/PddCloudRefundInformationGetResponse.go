package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudRefundInformationGetResponse struct {
	pop.PopBaseResponse
	AfterSalesReason *string `json:"after_sales_reason,omitempty"`
	AfterSalesStatus *int `json:"after_sales_status,omitempty"`
	AfterSalesType *int `json:"after_sales_type,omitempty"`
	ConfirmTime *int64 `json:"confirm_time,omitempty"`
	DiscountAmount *int `json:"discount_amount,omitempty"`
	DisputeRefundStatus *int `json:"dispute_refund_status,omitempty"`
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	ExchangeShippingDetail *PddCloudRefundInformationGetResponseExchangeShippingDetail `json:"exchange_shipping_detail,omitempty"`
	ExistImages *bool `json:"exist_images,omitempty"`
	ExpireTime *int64 `json:"expire_time,omitempty"`
	ExpressNo *string `json:"express_no,omitempty"`
	GoodsNumber *int `json:"goods_number,omitempty"`
	GoodsPrice *int `json:"goods_price,omitempty"`
	Id *int64 `json:"id,omitempty"`
	Images []*string `json:"images,omitempty"`
	JoinOrNot *string `json:"join_or_not,omitempty"`
	OrderAmount *int64 `json:"order_amount,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	PartAfterSalesType *int `json:"part_after_sales_type,omitempty"`
	PartAfterSalesValue *int `json:"part_after_sales_value,omitempty"`
	RecreatedAt *int64 `json:"recreated_at,omitempty"`
	RefundAmount *int `json:"refund_amount,omitempty"`
	RefundOperatorRole *int `json:"refund_operator_role,omitempty"`
	Remark *string `json:"remark,omitempty"`
	ShippingName *string `json:"shipping_name,omitempty"`
	ShippingStatus *int `json:"shipping_status,omitempty"`
	SkuId *string `json:"sku_id,omitempty"`
	SpeedRefundFlag *int `json:"speed_refund_flag,omitempty"`
	SubCode *int `json:"sub_code,omitempty"`
	SubMsg *string `json:"sub_msg,omitempty"`
	UpdatedTime *string `json:"updated_time,omitempty"`
	UserShippingStatus *string `json:"user_shipping_status,omitempty"`
}

type PddCloudRefundInformationGetResponseExchangeShippingDetail struct {
	CustomerSendBackShipId *int `json:"customer_send_back_ship_id,omitempty"`
	CustomerSendBackTrunkNumber *string `json:"customer_send_back_trunk_number,omitempty"`
	ExchangeGoodsName *string `json:"exchange_goods_name,omitempty"`
	ExchangeGoodsNumber *int `json:"exchange_goods_number,omitempty"`
	ExchangeGoodsPrice *int64 `json:"exchange_goods_price,omitempty"`
	ExchangeReceiverCity *string `json:"exchange_receiver_city,omitempty"`
	ExchangeReceiverCityId *int64 `json:"exchange_receiver_city_id,omitempty"`
	ExchangeReceiverProvince *string `json:"exchange_receiver_province,omitempty"`
	ExchangeReceiverProvinceId *int64 `json:"exchange_receiver_province_id,omitempty"`
	ExchangeReceiverTown *string `json:"exchange_receiver_town,omitempty"`
	ExchangeReceiverTownId *int64 `json:"exchange_receiver_town_id,omitempty"`
	FastExchangeExpireTime *int64 `json:"fast_exchange_expire_time,omitempty"`
	IsFastExchange *bool `json:"is_fast_exchange,omitempty"`
	MerchantExchangeDetailAddress *string `json:"merchant_exchange_detail_address,omitempty"`
	MerchantExchangeDetailAddressMask *string `json:"merchant_exchange_detail_address_mask,omitempty"`
	MerchantExchangeDetailPhone *string `json:"merchant_exchange_detail_phone,omitempty"`
	MerchantExchangeDetailPhoneMask *string `json:"merchant_exchange_detail_phone_mask,omitempty"`
	MerchantExchangeDetailReceiver *string `json:"merchant_exchange_detail_receiver,omitempty"`
	MerchantExchangeDetailReceiverMask *string `json:"merchant_exchange_detail_receiver_mask,omitempty"`
	MerchantExchangeShipId *int `json:"merchant_exchange_ship_id,omitempty"`
	MerchantExchangeTrunkNumber *string `json:"merchant_exchange_trunk_number,omitempty"`
	SkuIdExchange *string `json:"sku_id_exchange,omitempty"`
}
