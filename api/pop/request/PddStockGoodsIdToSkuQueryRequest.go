package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddStockGoodsIdToSkuQueryRequest struct {
	pop.BaseRequest
	GoodsId *int64 `json:"goods_id,omitempty"`
	NeedOffsale *bool `json:"need_offsale,omitempty"`
	WareId *int64 `json:"ware_id,omitempty"`
}

func (r *PddStockGoodsIdToSkuQueryRequest) GetType() string { return "pdd.stock.goods.id.to.sku.query" }

func (r *PddStockGoodsIdToSkuQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_id", r.GoodsId)
	pop.SetParam(m, "need_offsale", r.NeedOffsale)
	pop.SetParam(m, "ware_id", r.WareId)
	return m
}
