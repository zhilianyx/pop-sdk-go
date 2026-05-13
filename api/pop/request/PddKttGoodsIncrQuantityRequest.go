package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttGoodsIncrQuantityRequest struct {
	pop.BaseRequest
	GoodsId *int64 `json:"goods_id,omitempty"`
	ModifyQuantityType *int `json:"modify_quantity_type,omitempty"`
	QuantityDelta *int `json:"quantity_delta,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
}

func (r *PddKttGoodsIncrQuantityRequest) GetType() string { return "pdd.ktt.goods.incr.quantity" }

func (r *PddKttGoodsIncrQuantityRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_id", r.GoodsId)
	pop.SetParam(m, "modify_quantity_type", r.ModifyQuantityType)
	pop.SetParam(m, "quantity_delta", r.QuantityDelta)
	pop.SetParam(m, "sku_id", r.SkuId)
	return m
}
