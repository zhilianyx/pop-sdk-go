package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsTemplatePropertyValueSearchRequest struct {
	pop.BaseRequest
	CatId *int64 `json:"cat_id,omitempty"`
	PageNum *int `json:"page_num,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	ParentVid *int64 `json:"parent_vid,omitempty"`
	TemplatePid *int64 `json:"template_pid,omitempty"`
	Value *string `json:"value,omitempty"`
	RefPid *int64 `json:"ref_pid,omitempty"`
}

func (r *PddGoodsTemplatePropertyValueSearchRequest) GetType() string { return "pdd.goods.template.property.value.search" }

func (r *PddGoodsTemplatePropertyValueSearchRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cat_id", r.CatId)
	pop.SetParam(m, "page_num", r.PageNum)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "parent_vid", r.ParentVid)
	pop.SetParam(m, "template_pid", r.TemplatePid)
	pop.SetParam(m, "value", r.Value)
	pop.SetParam(m, "ref_pid", r.RefPid)
	return m
}
