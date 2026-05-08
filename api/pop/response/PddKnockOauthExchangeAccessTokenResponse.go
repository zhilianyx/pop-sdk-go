package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKnockOauthExchangeAccessTokenResponse struct {
	pop.PopBaseResponse
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKnockOauthExchangeAccessTokenResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKnockOauthExchangeAccessTokenResponseResult struct {
	AccessToken *string `json:"access_token,omitempty"`
	ExpireIn *int64 `json:"expire_in,omitempty"`
	RefreshToken *string `json:"refresh_token,omitempty"`
	Scope *string `json:"scope,omitempty"`
}
