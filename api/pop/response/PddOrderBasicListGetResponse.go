package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOrderBasicListGetResponse struct {
	pop.PopBaseResponse
	OrderBasicListGetResponse *PddOrderBasicListGetResponseOrderBasicListGetResponse `json:"order_basic_list_get_response,omitempty"`
}

type PddOrderBasicListGetResponseOrderBasicListGetResponse struct {
	HasNext *bool `json:"has_next,omitempty"`
	OrderList []PddOrderBasicListGetResponseOrderBasicListGetResponseOrderListItem `json:"order_list,omitempty"`
	TotalCount *int `json:"total_count,omitempty"`
}

type PddOrderBasicListGetResponseOrderBasicListGetResponseOrderListItem struct {
	CatId1 *int64 `json:"cat_id_1,omitempty"`
	CatId2 *int64 `json:"cat_id_2,omitempty"`
	CatId3 *int64 `json:"cat_id_3,omitempty"`
	CatId4 *int64 `json:"cat_id_4,omitempty"`
	ConfirmTime *string `json:"confirm_time,omitempty"`
	DeliveryHomeValue *float64 `json:"delivery_home_value,omitempty"`
	DeliveryInstallValue *float64 `json:"delivery_install_value,omitempty"`
	DiscountAmount *float64 `json:"discount_amount,omitempty"`
	GoodsAmount *float64 `json:"goods_amount,omitempty"`
	HomeDeliveryType *int `json:"home_delivery_type,omitempty"`
	HomeInstallValue *float64 `json:"home_install_value,omitempty"`
	IsLuckyFlag *int `json:"is_lucky_flag,omitempty"`
	ItemList []PddOrderBasicListGetResponseOrderBasicListGetResponseOrderListItemItemListItem `json:"item_list,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	OrderStatus *int `json:"order_status,omitempty"`
	PayAmount *float64 `json:"pay_amount,omitempty"`
	PlatformDiscount *float64 `json:"platform_discount,omitempty"`
	Postage *float64 `json:"postage,omitempty"`
	RefundStatus *int `json:"refund_status,omitempty"`
	RiskControlStatus *int `json:"risk_control_status,omitempty"`
	SellerDiscount *float64 `json:"seller_discount,omitempty"`
	StepOrderInfo *PddOrderBasicListGetResponseOrderBasicListGetResponseOrderListItemStepOrderInfo `json:"step_order_info,omitempty"`
	TradeType *int `json:"trade_type,omitempty"`
	UpdatedAt *string `json:"updated_at,omitempty"`
}

type PddOrderBasicListGetResponseOrderBasicListGetResponseOrderListItemItemListItem struct {
	GoodsCount *int `json:"goods_count,omitempty"`
	GoodsId *string `json:"goods_id,omitempty"`
	GoodsImg *string `json:"goods_img,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsPrice *float64 `json:"goods_price,omitempty"`
	GoodsSpec *string `json:"goods_spec,omitempty"`
	OuterGoodsId *string `json:"outer_goods_id,omitempty"`
	OuterId *string `json:"outer_id,omitempty"`
	SkuId *string `json:"sku_id,omitempty"`
}

type PddOrderBasicListGetResponseOrderBasicListGetResponseOrderListItemStepOrderInfo struct {
	AdvancedPaidFee *float64 `json:"advanced_paid_fee,omitempty"`
	StepDiscountAmount *float64 `json:"step_discount_amount,omitempty"`
	StepPaidFee *float64 `json:"step_paid_fee,omitempty"`
	StepTradeStatus *int `json:"step_trade_status,omitempty"`
}
