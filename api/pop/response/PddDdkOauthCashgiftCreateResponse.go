package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkOauthCashgiftCreateResponse struct {
	pop.PopBaseResponse
	CreateCashgiftResponse *PddDdkOauthCashgiftCreateResponseCreateCashgiftResponse `json:"create_cashgift_response,omitempty"`
}

type PddDdkOauthCashgiftCreateResponseCreateCashgiftResponse struct {
	CashGiftId *int64 `json:"cash_gift_id,omitempty"`
	Success *bool `json:"success,omitempty"`
}
