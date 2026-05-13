package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsListGetRequest struct {
	pop.BaseRequest
	CostTemplateId *int64 `json:"cost_template_id,omitempty"`
	CreatedAtEnd *int64 `json:"created_at_end,omitempty"`
	CreatedAtFrom *int64 `json:"created_at_from,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	IsOnsale *int `json:"is_onsale,omitempty"`
	OuterGoodsId *string `json:"outer_goods_id,omitempty"`
	OuterId *string `json:"outer_id,omitempty"`
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
}

func (r *PddGoodsListGetRequest) GetType() string { return "pdd.goods.list.get" }

func (r *PddGoodsListGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cost_template_id", r.CostTemplateId)
	pop.SetParam(m, "created_at_end", r.CreatedAtEnd)
	pop.SetParam(m, "created_at_from", r.CreatedAtFrom)
	pop.SetParam(m, "goods_name", r.GoodsName)
	pop.SetParam(m, "is_onsale", r.IsOnsale)
	pop.SetParam(m, "outer_goods_id", r.OuterGoodsId)
	pop.SetParam(m, "outer_id", r.OuterId)
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	return m
}
