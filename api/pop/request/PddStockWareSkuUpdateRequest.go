package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddStockWareSkuUpdateRequest struct {
	pop.BaseRequest
	WareId *int64 `json:"ware_id,omitempty"`
	WareSkus []PddStockWareSkuUpdateRequestWareSkusItem `json:"ware_skus,omitempty"`
}

func (r *PddStockWareSkuUpdateRequest) GetType() string { return "pdd.stock.ware.sku.update" }

func (r *PddStockWareSkuUpdateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "ware_id", r.WareId)
	pop.SetParam(m, "ware_skus", r.WareSkus)
	return m
}

type PddStockWareSkuUpdateRequestWareSkusItem struct {
	SkuId *int64 `json:"sku_id,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
}
