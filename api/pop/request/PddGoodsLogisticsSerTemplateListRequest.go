package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsLogisticsSerTemplateListRequest struct {
	pop.BaseRequest
	Length *int `json:"length,omitempty"`
	QueryType *int `json:"query_type,omitempty"`
	Start *int `json:"start,omitempty"`
	TemplateType *int `json:"template_type,omitempty"`
}

func (r *PddGoodsLogisticsSerTemplateListRequest) GetType() string { return "pdd.goods.logistics.ser.template.list" }

func (r *PddGoodsLogisticsSerTemplateListRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "length", r.Length)
	pop.SetParam(m, "query_type", r.QueryType)
	pop.SetParam(m, "start", r.Start)
	pop.SetParam(m, "template_type", r.TemplateType)
	return m
}
