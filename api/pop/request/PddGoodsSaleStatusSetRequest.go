package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsSaleStatusSetRequest struct {
	pop.BaseRequest
	GoodsId *int64 `json:"goods_id,omitempty"`
	IsOnsale *int `json:"is_onsale,omitempty"`
}

func (r *PddGoodsSaleStatusSetRequest) GetType() string { return "pdd.goods.sale.status.set" }

func (r *PddGoodsSaleStatusSetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_id", r.GoodsId)
	pop.SetParam(m, "is_onsale", r.IsOnsale)
	return m
}
