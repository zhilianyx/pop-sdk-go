package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttGoodsQueryListResponse struct {
	pop.PopBaseResponse
	KttGoodsQueryListResponse *PddKttGoodsQueryListResponseKttGoodsQueryListResponse `json:"ktt_goods_query_list_response,omitempty"`
}

type PddKttGoodsQueryListResponseKttGoodsQueryListResponse struct {
	GoodsList []PddKttGoodsQueryListResponseKttGoodsQueryListResponseGoodsListItem `json:"goods_list,omitempty"`
	Total *int64 `json:"total,omitempty"`
}

type PddKttGoodsQueryListResponseKttGoodsQueryListResponseGoodsListItem struct {
	ActivityNo *string `json:"activity_no,omitempty"`
	CategoryName *string `json:"category_name,omitempty"`
	CreateTime *int64 `json:"create_time,omitempty"`
	GoodsDesc *string `json:"goods_desc,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsImageList []*string `json:"goods_image_list,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	IsActivityDelete *int `json:"is_activity_delete,omitempty"`
	LimitBuy *int `json:"limit_buy,omitempty"`
	MarketPrice *int64 `json:"market_price,omitempty"`
	SkuList []PddKttGoodsQueryListResponseKttGoodsQueryListResponseGoodsListItemSkuListItem `json:"sku_list,omitempty"`
	UpdateTime *int64 `json:"update_time,omitempty"`
}

type PddKttGoodsQueryListResponseKttGoodsQueryListResponseGoodsListItemSkuListItem struct {
	ExternalSkuId *string `json:"external_sku_id,omitempty"`
	GoodsPurchasePrice *int64 `json:"goods_purchase_price,omitempty"`
	PriceInFen *int64 `json:"price_in_fen,omitempty"`
	Quantity *int64 `json:"quantity,omitempty"`
	QuantityType *int `json:"quantity_type,omitempty"`
	ReserveQuantity *int64 `json:"reserve_quantity,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	SoldQuantity *int64 `json:"sold_quantity,omitempty"`
	SpecList []PddKttGoodsQueryListResponseKttGoodsQueryListResponseGoodsListItemSkuListItemSpecListItem `json:"spec_list,omitempty"`
	SpecName *string `json:"spec_name,omitempty"`
	ThumbUrl *string `json:"thumb_url,omitempty"`
	TotalQuantity *int64 `json:"total_quantity,omitempty"`
}

type PddKttGoodsQueryListResponseKttGoodsQueryListResponseGoodsListItemSkuListItemSpecListItem struct {
	Name *string `json:"name,omitempty"`
	ParentName *string `json:"parent_name,omitempty"`
	SpecId *int64 `json:"spec_id,omitempty"`
}
