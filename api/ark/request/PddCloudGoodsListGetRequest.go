package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddCloudGoodsListGetRequest struct {
	pop.BaseRequest
	CostTemplateId *int64 `json:"cost_template_id,omitempty"`
	ExtParam *int64 `json:"ext_param,omitempty"`
	ExtendProps *string `json:"extend_props,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	IsOnsale *int `json:"is_onsale,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	OuterGoodsId *string `json:"outer_goods_id,omitempty"`
	OuterId *string `json:"outer_id,omitempty"`
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	QueryTimeEnd *int64 `json:"query_time_end,omitempty"`
	QueryTimeFrom *int64 `json:"query_time_from,omitempty"`
	QueryTimeType *int `json:"query_time_type,omitempty"`
}

func (r *PddCloudGoodsListGetRequest) GetType() string { return "pdd.cloud.goods.list.get" }

func (r *PddCloudGoodsListGetRequest) GetPlatform() int { return 1 }

func (r *PddCloudGoodsListGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cost_template_id", r.CostTemplateId)
	pop.SetParam(m, "ext_param", r.ExtParam)
	pop.SetParam(m, "extend_props", r.ExtendProps)
	pop.SetParam(m, "goods_name", r.GoodsName)
	pop.SetParam(m, "is_onsale", r.IsOnsale)
	pop.SetParam(m, "mall_id", r.MallId)
	pop.SetParam(m, "outer_goods_id", r.OuterGoodsId)
	pop.SetParam(m, "outer_id", r.OuterId)
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "query_time_end", r.QueryTimeEnd)
	pop.SetParam(m, "query_time_from", r.QueryTimeFrom)
	pop.SetParam(m, "query_time_type", r.QueryTimeType)
	return m
}
