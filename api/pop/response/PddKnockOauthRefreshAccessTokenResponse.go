package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKnockOauthRefreshAccessTokenResponse struct {
	pop.PopBaseResponse
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKnockOauthRefreshAccessTokenResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKnockOauthRefreshAccessTokenResponseResult struct {
	AccessToken *string `json:"access_token,omitempty"`
	ExpireIn *int64 `json:"expire_in,omitempty"`
	RefreshToken *string `json:"refresh_token,omitempty"`
	Scope *string `json:"scope,omitempty"`
}
