package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkOauthCashgiftStatusUpdateResponse struct {
	pop.PopBaseResponse
	UpdateCashgiftResponse *PddDdkOauthCashgiftStatusUpdateResponseUpdateCashgiftResponse `json:"update_cashgift_response,omitempty"`
}

type PddDdkOauthCashgiftStatusUpdateResponseUpdateCashgiftResponse struct {
	CashGiftId *int64 `json:"cash_gift_id,omitempty"`
}
