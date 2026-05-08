package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkOauthCashgiftCreateRequest struct {
	pop.BaseRequest
	AcquireEndTime *int64 `json:"acquire_end_time,omitempty"`
	AcquireStartTime *int64 `json:"acquire_start_time,omitempty"`
	AutoTake *bool `json:"auto_take,omitempty"`
	CashgiftType *int `json:"cashgift_type,omitempty"`
	CouponAmount *int `json:"coupon_amount,omitempty"`
	CouponThresholdAmount *int `json:"coupon_threshold_amount,omitempty"`
	Duration *int `json:"duration,omitempty"`
	ExceptAmount *int `json:"except_amount,omitempty"`
	FetchRiskCheck *bool `json:"fetch_risk_check,omitempty"`
	FreezeCondition *int `json:"freeze_condition,omitempty"`
	FreezeWatchType *int `json:"freeze_watch_type,omitempty"`
	GenerateGlobal *bool `json:"generate_global,omitempty"`
	GoodsSignList []*string `json:"goods_sign_list,omitempty"`
	LinkAcquireLimit *int64 `json:"link_acquire_limit,omitempty"`
	Name *string `json:"name,omitempty"`
	PIdList []PddDdkOauthCashgiftCreateRequestPIdListItem `json:"p_id_list,omitempty"`
	Quantity *int64 `json:"quantity,omitempty"`
	RateDecreaseMonitor *bool `json:"rate_decrease_monitor,omitempty"`
	RelativeTimeType *int `json:"relative_time_type,omitempty"`
	TotalAmount *int64 `json:"total_amount,omitempty"`
	UserLimit *int `json:"user_limit,omitempty"`
	IsOpenRenew *bool `json:"is_open_renew,omitempty"`
	RemainCountForRenew *int `json:"remain_count_for_renew,omitempty"`
	RenewMaxNumberPerDay *int `json:"renew_max_number_per_day,omitempty"`
	RenewNumberPerTime *int `json:"renew_number_per_time,omitempty"`
}

func (r *PddDdkOauthCashgiftCreateRequest) GetType() string { return "pdd.ddk.oauth.cashgift.create" }

func (r *PddDdkOauthCashgiftCreateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "acquire_end_time", r.AcquireEndTime)
	pop.SetParam(m, "acquire_start_time", r.AcquireStartTime)
	pop.SetParam(m, "auto_take", r.AutoTake)
	pop.SetParam(m, "cashgift_type", r.CashgiftType)
	pop.SetParam(m, "coupon_amount", r.CouponAmount)
	pop.SetParam(m, "coupon_threshold_amount", r.CouponThresholdAmount)
	pop.SetParam(m, "duration", r.Duration)
	pop.SetParam(m, "except_amount", r.ExceptAmount)
	pop.SetParam(m, "fetch_risk_check", r.FetchRiskCheck)
	pop.SetParam(m, "freeze_condition", r.FreezeCondition)
	pop.SetParam(m, "freeze_watch_type", r.FreezeWatchType)
	pop.SetParam(m, "generate_global", r.GenerateGlobal)
	pop.SetParam(m, "goods_sign_list", r.GoodsSignList)
	pop.SetParam(m, "link_acquire_limit", r.LinkAcquireLimit)
	pop.SetParam(m, "name", r.Name)
	pop.SetParam(m, "p_id_list", r.PIdList)
	pop.SetParam(m, "quantity", r.Quantity)
	pop.SetParam(m, "rate_decrease_monitor", r.RateDecreaseMonitor)
	pop.SetParam(m, "relative_time_type", r.RelativeTimeType)
	pop.SetParam(m, "total_amount", r.TotalAmount)
	pop.SetParam(m, "user_limit", r.UserLimit)
	pop.SetParam(m, "is_open_renew", r.IsOpenRenew)
	pop.SetParam(m, "remain_count_for_renew", r.RemainCountForRenew)
	pop.SetParam(m, "renew_max_number_per_day", r.RenewMaxNumberPerDay)
	pop.SetParam(m, "renew_number_per_time", r.RenewNumberPerTime)
	return m
}

type PddDdkOauthCashgiftCreateRequestPIdListItem struct {
}
