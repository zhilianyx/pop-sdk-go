package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsChildSkuEditRequest struct {
	pop.BaseRequest
	GoodsCommitId *int64 `json:"goods_commit_id,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	Skus []PddGoodsChildSkuEditRequestSkusItem `json:"skus,omitempty"`
	SyncGoodsOperate *int `json:"sync_goods_operate,omitempty"`
}

func (r *PddGoodsChildSkuEditRequest) GetType() string { return "pdd.goods.child.sku.edit" }

func (r *PddGoodsChildSkuEditRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_commit_id", r.GoodsCommitId)
	pop.SetParam(m, "goods_id", r.GoodsId)
	pop.SetParam(m, "skus", r.Skus)
	pop.SetParam(m, "sync_goods_operate", r.SyncGoodsOperate)
	return m
}

type PddGoodsChildSkuEditRequestSkusItem struct {
	ChildSkus []PddGoodsChildSkuEditRequestSkusItemChildSkusItem `json:"child_skus,omitempty"`
	IsOnsale *int `json:"is_onsale,omitempty"`
	OutSkuSn *string `json:"out_sku_sn,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
}

type PddGoodsChildSkuEditRequestSkusItemChildSkusItem struct {
	Date *string `json:"date,omitempty"`
	GroupPrice *int64 `json:"group_price,omitempty"`
	QuantityDelta *int64 `json:"quantity_delta,omitempty"`
	SinglePrice *int64 `json:"single_price,omitempty"`
}
