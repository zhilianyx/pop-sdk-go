package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdyPdpUserDeleteRequest struct {
	pop.BaseRequest
	OwnerId *int64 `json:"owner_id,omitempty"`
}

func (r *PddDdyPdpUserDeleteRequest) GetType() string { return "pdd.ddy.pdp.user.delete" }

func (r *PddDdyPdpUserDeleteRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "owner_id", r.OwnerId)
	return m
}
