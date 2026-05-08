package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsCpsUnitQueryResponse struct {
	pop.PopBaseResponse
	CouponVo *PddGoodsCpsUnitQueryResponseCouponVo `json:"coupon_vo,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	Rate *int `json:"rate,omitempty"`
	RateToBe *int `json:"rate_to_be,omitempty"`
	RateToBeDay *string `json:"rate_to_be_day,omitempty"`
	Status *int `json:"status,omitempty"`
	StatusToBe *int `json:"status_to_be,omitempty"`
	StatusToBeDay *string `json:"status_to_be_day,omitempty"`
	UnitId *int64 `json:"unit_id,omitempty"`
}

type PddGoodsCpsUnitQueryResponseCouponVo struct {
	CouponEndTime *string `json:"coupon_end_time,omitempty"`
	CouponId *int64 `json:"coupon_id,omitempty"`
	CouponStartTime *string `json:"coupon_start_time,omitempty"`
	Discount *int `json:"discount,omitempty"`
	InitQuantity *int64 `json:"init_quantity,omitempty"`
	RemainQuantity *int64 `json:"remain_quantity,omitempty"`
}
