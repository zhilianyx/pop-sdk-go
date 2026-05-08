package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddRefundListIncrementGetResponse struct {
	pop.PopBaseResponse
	RefundIncrementGetResponse *PddRefundListIncrementGetResponseRefundIncrementGetResponse `json:"refund_increment_get_response,omitempty"`
}

type PddRefundListIncrementGetResponseRefundIncrementGetResponse struct {
	RefundList []PddRefundListIncrementGetResponseRefundIncrementGetResponseRefundListItem `json:"refund_list,omitempty"`
	TotalCount *int `json:"total_count,omitempty"`
}

type PddRefundListIncrementGetResponseRefundIncrementGetResponseRefundListItem struct {
	AfterSaleReason *string `json:"after_sale_reason,omitempty"`
	AfterSalesStatus *int `json:"after_sales_status,omitempty"`
	AfterSalesType *int `json:"after_sales_type,omitempty"`
	ConfirmTime *string `json:"confirm_time,omitempty"`
	CreatedTime *string `json:"created_time,omitempty"`
	DiscountAmount *string `json:"discount_amount,omitempty"`
	DisputeRefundStatus *int `json:"dispute_refund_status,omitempty"`
	GoodImage *string `json:"good_image,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsNumber *string `json:"goods_number,omitempty"`
	GoodsPrice *string `json:"goods_price,omitempty"`
	Id *int64 `json:"id,omitempty"`
	OrderAmount *string `json:"order_amount,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	OuterGoodsId *string `json:"outer_goods_id,omitempty"`
	OuterId *string `json:"outer_id,omitempty"`
	RefundAmount *string `json:"refund_amount,omitempty"`
	RefundOperatorRole *int `json:"refund_operator_role,omitempty"`
	ShippingName *string `json:"shipping_name,omitempty"`
	SkuId *string `json:"sku_id,omitempty"`
	SpeedRefundFlag *int `json:"speed_refund_flag,omitempty"`
	SpeedRefundStatus *string `json:"speed_refund_status,omitempty"`
	TrackingNumber *string `json:"tracking_number,omitempty"`
	UpdatedTime *string `json:"updated_time,omitempty"`
	UserShippingStatus *string `json:"user_shipping_status,omitempty"`
}
