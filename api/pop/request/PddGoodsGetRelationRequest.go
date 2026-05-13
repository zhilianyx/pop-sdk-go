package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsGetRelationRequest struct {
	pop.BaseRequest
	PddGoodsId []*int64 `json:"pdd_goods_id,omitempty"`
}

func (r *PddGoodsGetRelationRequest) GetType() string { return "pdd.goods.get.relation" }

func (r *PddGoodsGetRelationRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "pdd_goods_id", r.PddGoodsId)
	return m
}
