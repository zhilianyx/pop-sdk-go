package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddPromotionLimitedQualifiedGoodsGetRequest struct {
	pop.BaseRequest
	GoodsIdList []*int64 `json:"goods_id_list,omitempty"`
	IsValid *bool `json:"is_valid,omitempty"`
	PageNo *int `json:"page_no,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
}

func (r *PddPromotionLimitedQualifiedGoodsGetRequest) GetType() string { return "pdd.promotion.limited.qualified.goods.get" }

func (r *PddPromotionLimitedQualifiedGoodsGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_id_list", r.GoodsIdList)
	pop.SetParam(m, "is_valid", r.IsValid)
	pop.SetParam(m, "page_no", r.PageNo)
	pop.SetParam(m, "page_size", r.PageSize)
	return m
}
