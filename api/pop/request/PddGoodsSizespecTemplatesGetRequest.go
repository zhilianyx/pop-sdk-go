package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsSizespecTemplatesGetRequest struct {
	pop.BaseRequest
	ClassId *int64 `json:"class_id,omitempty"`
	Limit *int64 `json:"limit,omitempty"`
	Offset *int64 `json:"offset,omitempty"`
}

func (r *PddGoodsSizespecTemplatesGetRequest) GetType() string { return "pdd.goods.sizespec.templates.get" }

func (r *PddGoodsSizespecTemplatesGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "class_id", r.ClassId)
	pop.SetParam(m, "limit", r.Limit)
	pop.SetParam(m, "offset", r.Offset)
	return m
}
