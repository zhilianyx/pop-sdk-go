package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKnockOauthRefreshAccessTokenRequest struct {
	pop.BaseRequest
	KnockOauthTokenRefreshReq *PddKnockOauthRefreshAccessTokenRequestKnockOauthTokenRefreshReq `json:"knock_oauth_token_refresh_req,omitempty"`
}

func (r *PddKnockOauthRefreshAccessTokenRequest) GetType() string { return "pdd.knock.oauth.refresh.access.token" }

func (r *PddKnockOauthRefreshAccessTokenRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "knock_oauth_token_refresh_req", r.KnockOauthTokenRefreshReq)
	return m
}

type PddKnockOauthRefreshAccessTokenRequestKnockOauthTokenRefreshReq struct {
	AppId *string `json:"app_id,omitempty"`
	GrantType *string `json:"grant_type,omitempty"`
	RefreshToken *string `json:"refresh_token,omitempty"`
}
