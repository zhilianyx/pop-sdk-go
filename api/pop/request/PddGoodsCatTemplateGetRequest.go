package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsCatTemplateGetRequest struct {
	pop.BaseRequest
	CatId *int64 `json:"cat_id,omitempty"`
}

func (r *PddGoodsCatTemplateGetRequest) GetType() string { return "pdd.goods.cat.template.get" }

func (r *PddGoodsCatTemplateGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cat_id", r.CatId)
	return m
}
