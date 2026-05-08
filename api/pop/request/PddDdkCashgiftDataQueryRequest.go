package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkCashgiftDataQueryRequest struct {
	pop.BaseRequest
	CashGiftId *int64 `json:"cash_gift_id,omitempty"`
	EndTime *int64 `json:"end_time,omitempty"`
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	StartTime *int64 `json:"start_time,omitempty"`
}

func (r *PddDdkCashgiftDataQueryRequest) GetType() string { return "pdd.ddk.cashgift.data.query" }

func (r *PddDdkCashgiftDataQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cash_gift_id", r.CashGiftId)
	pop.SetParam(m, "end_time", r.EndTime)
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "start_time", r.StartTime)
	return m
}
