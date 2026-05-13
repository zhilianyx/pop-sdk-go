package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkCashgiftCreateResponse struct {
	pop.PopBaseResponse
	CreateCashgiftResponse *PddDdkCashgiftCreateResponseCreateCashgiftResponse `json:"create_cashgift_response,omitempty"`
}

type PddDdkCashgiftCreateResponseCreateCashgiftResponse struct {
	CashGiftId *int64 `json:"cash_gift_id,omitempty"`
	Success *bool `json:"success,omitempty"`
}
