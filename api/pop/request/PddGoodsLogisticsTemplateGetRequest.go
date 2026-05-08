package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsLogisticsTemplateGetRequest struct {
	pop.BaseRequest
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	GoodsStatus *int `json:"goods_status,omitempty"`
}

func (r *PddGoodsLogisticsTemplateGetRequest) GetType() string { return "pdd.goods.logistics.template.get" }

func (r *PddGoodsLogisticsTemplateGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "goods_status", r.GoodsStatus)
	return m
}
