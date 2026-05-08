package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsSkusGetRequest struct {
	pop.BaseRequest
	GoodsId *int64 `json:"goods_id,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
}

func (r *PddGoodsSkusGetRequest) GetType() string { return "pdd.goods.skus.get" }

func (r *PddGoodsSkusGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_id", r.GoodsId)
	pop.SetParam(m, "sku_id", r.SkuId)
	return m
}
