package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddExpressDepotInfoGetRequest struct {
	pop.BaseRequest
	DepotId *int64 `json:"depot_id,omitempty"`
}

func (r *PddExpressDepotInfoGetRequest) GetType() string { return "pdd.express.depot.info.get" }

func (r *PddExpressDepotInfoGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "depot_id", r.DepotId)
	return m
}
