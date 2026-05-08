package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKnockOauthExchangeIdentityResponse struct {
	pop.PopBaseResponse
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKnockOauthExchangeIdentityResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKnockOauthExchangeIdentityResponseResult struct {
	KnockId *string `json:"knock_id,omitempty"`
}
