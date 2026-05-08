package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudDtsOrderListIncrementGetRequest struct {
	pop.BaseRequest
	EndUpdatedAt *int64 `json:"end_updated_at,omitempty"`
	ExtId *int64 `json:"ext_id,omitempty"`
	ExtendProps *string `json:"extendProps,omitempty"`
	IsLuckyFlag *int `json:"is_lucky_flag,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	OrderSnList []*string `json:"order_sn_list,omitempty"`
	OrderStatus *int `json:"order_status,omitempty"`
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	RefundStatus *int `json:"refund_status,omitempty"`
	StartUpdatedAt *int64 `json:"start_updated_at,omitempty"`
	Token *string `json:"token,omitempty"`
	TradeType *int `json:"trade_type,omitempty"`
	UseHasNext *bool `json:"use_has_next,omitempty"`
}

func (r *PddCloudDtsOrderListIncrementGetRequest) GetType() string { return "pdd.cloud.dts.order.list.increment.get" }

func (r *PddCloudDtsOrderListIncrementGetRequest) GetPlatform() int { return 1 }

func (r *PddCloudDtsOrderListIncrementGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "end_updated_at", r.EndUpdatedAt)
	pop.SetParam(m, "ext_id", r.ExtId)
	pop.SetParam(m, "extendProps", r.ExtendProps)
	pop.SetParam(m, "is_lucky_flag", r.IsLuckyFlag)
	pop.SetParam(m, "mall_id", r.MallId)
	pop.SetParam(m, "order_sn_list", r.OrderSnList)
	pop.SetParam(m, "order_status", r.OrderStatus)
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "refund_status", r.RefundStatus)
	pop.SetParam(m, "start_updated_at", r.StartUpdatedAt)
	pop.SetParam(m, "token", r.Token)
	pop.SetParam(m, "trade_type", r.TradeType)
	pop.SetParam(m, "use_has_next", r.UseHasNext)
	return m
}
