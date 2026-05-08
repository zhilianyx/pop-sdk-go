package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkOauthCashgiftStatusUpdateRequest struct {
	pop.BaseRequest
	CashGiftId *int64 `json:"cash_gift_id,omitempty"`
	UpdateType *int `json:"update_type,omitempty"`
}

func (r *PddDdkOauthCashgiftStatusUpdateRequest) GetType() string { return "pdd.ddk.oauth.cashgift.status.update" }

func (r *PddDdkOauthCashgiftStatusUpdateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cash_gift_id", r.CashGiftId)
	pop.SetParam(m, "update_type", r.UpdateType)
	return m
}
