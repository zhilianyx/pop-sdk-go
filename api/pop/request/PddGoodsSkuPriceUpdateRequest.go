package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsSkuPriceUpdateRequest struct {
	pop.BaseRequest
	GoodsId *int64 `json:"goods_id,omitempty"`
	IgnoreEditWarn *bool `json:"ignore_edit_warn,omitempty"`
	MarketPrice *int64 `json:"market_price,omitempty"`
	MarketPriceInYuan *string `json:"market_price_in_yuan,omitempty"`
	SkuPriceList []PddGoodsSkuPriceUpdateRequestSkuPriceListItem `json:"sku_price_list,omitempty"`
	SyncGoodsOperate *int `json:"sync_goods_operate,omitempty"`
	TwoPiecesDiscount *int `json:"two_pieces_discount,omitempty"`
}

func (r *PddGoodsSkuPriceUpdateRequest) GetType() string { return "pdd.goods.sku.price.update" }

func (r *PddGoodsSkuPriceUpdateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_id", r.GoodsId)
	pop.SetParam(m, "ignore_edit_warn", r.IgnoreEditWarn)
	pop.SetParam(m, "market_price", r.MarketPrice)
	pop.SetParam(m, "market_price_in_yuan", r.MarketPriceInYuan)
	pop.SetParam(m, "sku_price_list", r.SkuPriceList)
	pop.SetParam(m, "sync_goods_operate", r.SyncGoodsOperate)
	pop.SetParam(m, "two_pieces_discount", r.TwoPiecesDiscount)
	return m
}

type PddGoodsSkuPriceUpdateRequestSkuPriceListItem struct {
	GroupPrice *int64 `json:"group_price,omitempty"`
	IsOnsale *int `json:"is_onsale,omitempty"`
	SinglePrice *int64 `json:"single_price,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
}
