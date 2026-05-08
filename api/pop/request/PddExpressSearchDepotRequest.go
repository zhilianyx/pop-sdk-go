package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddExpressSearchDepotRequest struct {
	pop.BaseRequest
	Code *string `json:"code,omitempty"`
	Length *int `json:"length,omitempty"`
	Name *string `json:"name,omitempty"`
	Start *int `json:"start,omitempty"`
}

func (r *PddExpressSearchDepotRequest) GetType() string { return "pdd.express.search.depot" }

func (r *PddExpressSearchDepotRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "code", r.Code)
	pop.SetParam(m, "length", r.Length)
	pop.SetParam(m, "name", r.Name)
	pop.SetParam(m, "start", r.Start)
	return m
}
