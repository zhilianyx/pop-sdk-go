package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPopAuthTokenCreateRequest struct {
	pop.BaseRequest
	Code *string `json:"code,omitempty"`
}

func (r *PddPopAuthTokenCreateRequest) GetType() string { return "pdd.pop.auth.token.create" }

func (r *PddPopAuthTokenCreateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "code", r.Code)
	return m
}
