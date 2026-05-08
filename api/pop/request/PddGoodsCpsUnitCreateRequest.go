package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsCpsUnitCreateRequest struct {
	pop.BaseRequest
	Units []PddGoodsCpsUnitCreateRequestUnitsItem `json:"units,omitempty"`
}

func (r *PddGoodsCpsUnitCreateRequest) GetType() string { return "pdd.goods.cps.unit.create" }

func (r *PddGoodsCpsUnitCreateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "units", r.Units)
	return m
}

type PddGoodsCpsUnitCreateRequestUnitsItem struct {
	GoodsId *int64 `json:"goods_id,omitempty"`
	Rate *int64 `json:"rate,omitempty"`
	CouponId *int64 `json:"coupon_id,omitempty"`
	CouponStartTime *string `json:"coupon_start_time,omitempty"`
	CouponEndTime *string `json:"coupon_end_time,omitempty"`
	Discount *int64 `json:"discount,omitempty"`
	InitQuantity *int64 `json:"init_quantity,omitempty"`
	RemainQuantity *int64 `json:"remain_quantity,omitempty"`
	Duration *int `json:"duration,omitempty"`
}
