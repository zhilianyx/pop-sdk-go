package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKnockOauthExchangeAccessTokenRequest struct {
	pop.BaseRequest
	KnockAccessTokenExchangeReq *PddKnockOauthExchangeAccessTokenRequestKnockAccessTokenExchangeReq `json:"knock_access_token_exchange_req,omitempty"`
}

func (r *PddKnockOauthExchangeAccessTokenRequest) GetType() string { return "pdd.knock.oauth.exchange.access.token" }

func (r *PddKnockOauthExchangeAccessTokenRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "knock_access_token_exchange_req", r.KnockAccessTokenExchangeReq)
	return m
}

type PddKnockOauthExchangeAccessTokenRequestKnockAccessTokenExchangeReq struct {
	AppId *string `json:"app_id,omitempty"`
	Code *string `json:"code,omitempty"`
	GrantType *string `json:"grant_type,omitempty"`
	Sign *string `json:"sign,omitempty"`
}
