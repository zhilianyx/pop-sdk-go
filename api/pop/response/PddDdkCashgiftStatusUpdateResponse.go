package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkCashgiftStatusUpdateResponse struct {
	pop.PopBaseResponse
	UpdateCashgiftResponse *PddDdkCashgiftStatusUpdateResponseUpdateCashgiftResponse `json:"update_cashgift_response,omitempty"`
}

type PddDdkCashgiftStatusUpdateResponseUpdateCashgiftResponse struct {
	CashGiftId *int64 `json:"cash_gift_id,omitempty"`
}
