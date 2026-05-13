package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddExpressDepotListGetRequest struct {
	pop.BaseRequest
	Length *int64 `json:"length,omitempty"`
	Start *int64 `json:"start,omitempty"`
}

func (r *PddExpressDepotListGetRequest) GetType() string { return "pdd.express.depot.list.get" }

func (r *PddExpressDepotListGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "length", r.Length)
	pop.SetParam(m, "start", r.Start)
	return m
}
