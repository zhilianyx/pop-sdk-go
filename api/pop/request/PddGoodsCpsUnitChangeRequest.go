package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsCpsUnitChangeRequest struct {
	pop.BaseRequest
	CouponEndTime *string `json:"coupon_end_time,omitempty"`
	CouponId *int64 `json:"coupon_id,omitempty"`
	CouponSn *string `json:"coupon_sn,omitempty"`
	CouponStartTime *string `json:"coupon_start_time,omitempty"`
	Discount *int `json:"discount,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	InitQuantity *int64 `json:"init_quantity,omitempty"`
	Rate *int `json:"rate,omitempty"`
	RemainQuantity *int64 `json:"remain_quantity,omitempty"`
	Duration *int `json:"duration,omitempty"`
}

func (r *PddGoodsCpsUnitChangeRequest) GetType() string { return "pdd.goods.cps.unit.change" }

func (r *PddGoodsCpsUnitChangeRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "coupon_end_time", r.CouponEndTime)
	pop.SetParam(m, "coupon_id", r.CouponId)
	pop.SetParam(m, "coupon_sn", r.CouponSn)
	pop.SetParam(m, "coupon_start_time", r.CouponStartTime)
	pop.SetParam(m, "discount", r.Discount)
	pop.SetParam(m, "goods_id", r.GoodsId)
	pop.SetParam(m, "init_quantity", r.InitQuantity)
	pop.SetParam(m, "rate", r.Rate)
	pop.SetParam(m, "remain_quantity", r.RemainQuantity)
	pop.SetParam(m, "duration", r.Duration)
	return m
}
