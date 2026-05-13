package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsQuantityUpdateRequest struct {
	pop.BaseRequest
	ForceUpdate *bool `json:"force_update,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	OuterId *string `json:"outer_id,omitempty"`
	Quantity *int64 `json:"quantity,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	UpdateType *int `json:"update_type,omitempty"`
}

func (r *PddGoodsQuantityUpdateRequest) GetType() string { return "pdd.goods.quantity.update" }

func (r *PddGoodsQuantityUpdateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "force_update", r.ForceUpdate)
	pop.SetParam(m, "goods_id", r.GoodsId)
	pop.SetParam(m, "outer_id", r.OuterId)
	pop.SetParam(m, "quantity", r.Quantity)
	pop.SetParam(m, "sku_id", r.SkuId)
	pop.SetParam(m, "update_type", r.UpdateType)
	return m
}
