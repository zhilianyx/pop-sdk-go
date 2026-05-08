package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsMaterialDeleteRequest struct {
	pop.BaseRequest
	MaterialId *int64 `json:"material_id,omitempty"`
}

func (r *PddGoodsMaterialDeleteRequest) GetType() string { return "pdd.goods.material.delete" }

func (r *PddGoodsMaterialDeleteRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "material_id", r.MaterialId)
	return m
}
