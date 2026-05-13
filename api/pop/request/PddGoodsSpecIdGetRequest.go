package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsSpecIdGetRequest struct {
	pop.BaseRequest
	ParentSpecId *int64 `json:"parent_spec_id,omitempty"`
	SpecName *string `json:"spec_name,omitempty"`
}

func (r *PddGoodsSpecIdGetRequest) GetType() string { return "pdd.goods.spec.id.get" }

func (r *PddGoodsSpecIdGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "parent_spec_id", r.ParentSpecId)
	pop.SetParam(m, "spec_name", r.SpecName)
	return m
}
