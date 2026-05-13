package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTicketGoodsQueryResponse struct {
	pop.PopBaseResponse
	GoodsDetailGetResponse *PddTicketGoodsQueryResponseGoodsDetailGetResponse `json:"goods_detail_get_response,omitempty"`
}

type PddTicketGoodsQueryResponseGoodsDetailGetResponse struct {
	CarouselGallery []*string `json:"carousel_gallery,omitempty"`
	CarouselVideo []PddTicketGoodsQueryResponseGoodsDetailGetResponseCarouselVideoItem `json:"carousel_video,omitempty"`
	CatId *int `json:"cat_id,omitempty"`
	CodeMode *int `json:"code_mode,omitempty"`
	CommitStatus *int `json:"commit_status,omitempty"`
	DetailGallery []*string `json:"detail_gallery,omitempty"`
	GoodsDesc *string `json:"goods_desc,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsProperties []PddTicketGoodsQueryResponseGoodsDetailGetResponseGoodsPropertiesItem `json:"goods_properties,omitempty"`
	GoodsStatus *int `json:"goods_status,omitempty"`
	MarketPrice *int64 `json:"market_price,omitempty"`
	OutGoodsSn *string `json:"out_goods_sn,omitempty"`
	ReserveLimitRule *string `json:"reserve_limit_rule,omitempty"`
	SkuList []PddTicketGoodsQueryResponseGoodsDetailGetResponseSkuListItem `json:"sku_list,omitempty"`
	SkuType *int `json:"sku_type,omitempty"`
}

type PddTicketGoodsQueryResponseGoodsDetailGetResponseCarouselVideoItem struct {
	FileId *int64 `json:"file_id,omitempty"`
	VideoUrl *string `json:"video_url,omitempty"`
}

type PddTicketGoodsQueryResponseGoodsDetailGetResponseGoodsPropertiesItem struct {
	ParentSpecId *int64 `json:"parent_spec_id,omitempty"`
	RefPid *int64 `json:"ref_pid,omitempty"`
	SpecId *int64 `json:"spec_id,omitempty"`
	Value *string `json:"value,omitempty"`
	ValueUnit *string `json:"value_unit,omitempty"`
	Vid *int64 `json:"vid,omitempty"`
}

type PddTicketGoodsQueryResponseGoodsDetailGetResponseSkuListItem struct {
	ChildSkus []PddTicketGoodsQueryResponseGoodsDetailGetResponseSkuListItemChildSkusItem `json:"child_skus,omitempty"`
	GroupPrice *int64 `json:"group_price,omitempty"`
	IsOnsale *int `json:"is_onsale,omitempty"`
	OutSkuSn *string `json:"out_sku_sn,omitempty"`
	Quantity *int64 `json:"quantity,omitempty"`
	QuantityDelta *int64 `json:"quantity_delta,omitempty"`
	ReserveQuantity *int64 `json:"reserve_quantity,omitempty"`
	RuleId *string `json:"rule_id,omitempty"`
	SinglePrice *int64 `json:"single_price,omitempty"`
	SkuId *string `json:"sku_id,omitempty"`
	Spec []PddTicketGoodsQueryResponseGoodsDetailGetResponseSkuListItemSpecItem `json:"spec,omitempty"`
	ThumbUrl *string `json:"thumb_url,omitempty"`
}

type PddTicketGoodsQueryResponseGoodsDetailGetResponseSkuListItemChildSkusItem struct {
	Date *string `json:"date,omitempty"`
	GroupPrice *int64 `json:"group_price,omitempty"`
	Quantity *int64 `json:"quantity,omitempty"`
	QuantityDelta *int64 `json:"quantity_delta,omitempty"`
	ReserveQuantity *int64 `json:"reserve_quantity,omitempty"`
	SinglePrice *int64 `json:"single_price,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
}

type PddTicketGoodsQueryResponseGoodsDetailGetResponseSkuListItemSpecItem struct {
	ParentId *int64 `json:"parent_id,omitempty"`
	ParentName *string `json:"parent_name,omitempty"`
	SpecId *int64 `json:"spec_id,omitempty"`
	SpecName *string `json:"spec_name,omitempty"`
}
