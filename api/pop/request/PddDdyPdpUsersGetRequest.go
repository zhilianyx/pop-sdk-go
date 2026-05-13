package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdyPdpUsersGetRequest struct {
	pop.BaseRequest
	OwnerId *int64 `json:"owner_id,omitempty"`
	StartModified *string `json:"start_modified,omitempty"`
	EndModified *string `json:"end_modified,omitempty"`
	PageNo *int `json:"page_no,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
}

func (r *PddDdyPdpUsersGetRequest) GetType() string { return "pdd.ddy.pdp.users.get" }

func (r *PddDdyPdpUsersGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "owner_id", r.OwnerId)
	pop.SetParam(m, "start_modified", r.StartModified)
	pop.SetParam(m, "end_modified", r.EndModified)
	pop.SetParam(m, "page_no", r.PageNo)
	pop.SetParam(m, "page_size", r.PageSize)
	return m
}
