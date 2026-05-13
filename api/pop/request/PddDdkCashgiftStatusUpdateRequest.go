package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkCashgiftStatusUpdateRequest struct {
	pop.BaseRequest
	CashGiftId *int64 `json:"cash_gift_id,omitempty"`
	UpdateType *int `json:"update_type,omitempty"`
}

func (r *PddDdkCashgiftStatusUpdateRequest) GetType() string { return "pdd.ddk.cashgift.status.update" }

func (r *PddDdkCashgiftStatusUpdateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cash_gift_id", r.CashGiftId)
	pop.SetParam(m, "update_type", r.UpdateType)
	return m
}
