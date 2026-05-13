package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsSizespecMetaGetRequest struct {
	pop.BaseRequest
	ClassId *int `json:"class_id,omitempty"`
}

func (r *PddGoodsSizespecMetaGetRequest) GetType() string { return "pdd.goods.sizespec.meta.get" }

func (r *PddGoodsSizespecMetaGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "class_id", r.ClassId)
	return m
}
