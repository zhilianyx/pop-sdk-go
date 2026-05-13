package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsOuterCatMappingGetRequest struct {
	pop.BaseRequest
	OuterCatId *int64 `json:"outer_cat_id,omitempty"`
	OuterCatName *string `json:"outer_cat_name,omitempty"`
	OuterGoodsName *string `json:"outer_goods_name,omitempty"`
}

func (r *PddGoodsOuterCatMappingGetRequest) GetType() string { return "pdd.goods.outer.cat.mapping.get" }

func (r *PddGoodsOuterCatMappingGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "outer_cat_id", r.OuterCatId)
	pop.SetParam(m, "outer_cat_name", r.OuterCatName)
	pop.SetParam(m, "outer_goods_name", r.OuterGoodsName)
	return m
}
