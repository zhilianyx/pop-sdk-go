package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkCashgiftDataQueryResponse struct {
	pop.PopBaseResponse
	CashgiftDataResponse *PddDdkCashgiftDataQueryResponseCashgiftDataResponse `json:"cashgift_data_response,omitempty"`
}

type PddDdkCashgiftDataQueryResponseCashgiftDataResponse struct {
	AvailableBalance *int64 `json:"available_balance,omitempty"`
	List []PddDdkCashgiftDataQueryResponseCashgiftDataResponseListItem `json:"list,omitempty"`
	Total *int `json:"total,omitempty"`
}

type PddDdkCashgiftDataQueryResponseCashgiftDataResponseListItem struct {
	Amount *int64 `json:"amount,omitempty"`
	CashGiftId *int64 `json:"cash_gift_id,omitempty"`
	CashGiftName *string `json:"cash_gift_name,omitempty"`
	CouponAmount *int `json:"couponAmount,omitempty"`
	FetchAmount *int64 `json:"fetch_amount,omitempty"`
	FetchQuantity *int `json:"fetch_quantity,omitempty"`
	GoodsInfoList []PddDdkCashgiftDataQueryResponseCashgiftDataResponseListItemGoodsInfoListItem `json:"goods_info_list,omitempty"`
	IsOpenRenew *bool `json:"is_open_renew,omitempty"`
	OrderCouponAmount *int64 `json:"order_coupon_amount,omitempty"`
	OrderGmv *int64 `json:"order_gmv,omitempty"`
	OrderQuantity *int `json:"order_quantity,omitempty"`
	PrePromotionAmount *int64 `json:"pre_promotion_amount,omitempty"`
	Quantity *int `json:"quantity,omitempty"`
	RefundAmount *int64 `json:"refund_amount,omitempty"`
	RefundQuantity *int `json:"refund_quantity,omitempty"`
	RemainCountForRenew *int `json:"remain_count_for_renew,omitempty"`
	RenewCountToday *int `json:"renew_count_today,omitempty"`
	RenewCountTotal *int `json:"renew_count_total,omitempty"`
	RenewMaxNumberPerDay *int `json:"renew_max_number_per_day,omitempty"`
	RenewNumberPerTime *int `json:"renew_number_per_time,omitempty"`
	Status *int `json:"status,omitempty"`
}

type PddDdkCashgiftDataQueryResponseCashgiftDataResponseListItemGoodsInfoListItem struct {
	CouponDiscount *int64 `json:"coupon_discount,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsPrice *int64 `json:"goods_price,omitempty"`
	GoodsSign *string `json:"goods_sign,omitempty"`
	Rate *int `json:"rate,omitempty"`
}
