package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPmcUserCancelRequest struct {
	pop.BaseRequest
	OwnerId *string `json:"owner_id,omitempty"`
}

func (r *PddPmcUserCancelRequest) GetType() string { return "pdd.pmc.user.cancel" }

func (r *PddPmcUserCancelRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "owner_id", r.OwnerId)
	return m
}
