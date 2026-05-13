package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsCatRuleGetRequest struct {
	pop.BaseRequest
	CatId *int64 `json:"cat_id,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
}

func (r *PddGoodsCatRuleGetRequest) GetType() string { return "pdd.goods.cat.rule.get" }

func (r *PddGoodsCatRuleGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cat_id", r.CatId)
	pop.SetParam(m, "goods_id", r.GoodsId)
	return m
}
