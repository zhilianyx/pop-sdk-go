package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKnockOauthExchangeIdentityRequest struct {
	pop.BaseRequest
	KnockOauthIdentityExchangeReq *PddKnockOauthExchangeIdentityRequestKnockOauthIdentityExchangeReq `json:"knock_oauth_identity_exchange_req,omitempty"`
}

func (r *PddKnockOauthExchangeIdentityRequest) GetType() string { return "pdd.knock.oauth.exchange.identity" }

func (r *PddKnockOauthExchangeIdentityRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "knock_oauth_identity_exchange_req", r.KnockOauthIdentityExchangeReq)
	return m
}

type PddKnockOauthExchangeIdentityRequestKnockOauthIdentityExchangeReq struct {
	AccessToken *string `json:"access_token,omitempty"`
}
