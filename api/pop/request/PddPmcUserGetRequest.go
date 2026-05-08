package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPmcUserGetRequest struct {
	pop.BaseRequest
	OwnerId *string `json:"owner_id,omitempty"`
}

func (r *PddPmcUserGetRequest) GetType() string { return "pdd.pmc.user.get" }

func (r *PddPmcUserGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "owner_id", r.OwnerId)
	return m
}
