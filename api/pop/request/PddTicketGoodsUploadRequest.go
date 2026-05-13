package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTicketGoodsUploadRequest struct {
	pop.BaseRequest
	CarouselGallery []*string `json:"carousel_gallery,omitempty"`
	CarouselVideo []PddTicketGoodsUploadRequestCarouselVideoItem `json:"carousel_video,omitempty"`
	CatId *int64 `json:"cat_id,omitempty"`
	CodeMode *int `json:"code_mode,omitempty"`
	DetailGallery []*string `json:"detail_gallery,omitempty"`
	GoodsCommitId *int64 `json:"goods_commit_id,omitempty"`
	GoodsDesc *string `json:"goods_desc,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsProperties []PddTicketGoodsUploadRequestGoodsPropertiesItem `json:"goods_properties,omitempty"`
	IgnoreEditWarn *bool `json:"ignore_edit_warn,omitempty"`
	IsSubmit *int `json:"is_submit,omitempty"`
	MarketPrice *int64 `json:"market_price,omitempty"`
	OutGoodsSn *string `json:"out_goods_sn,omitempty"`
	ReserveLimitRule *string `json:"reserve_limit_rule,omitempty"`
	SkuList []PddTicketGoodsUploadRequestSkuListItem `json:"sku_list,omitempty"`
	SkuType *int `json:"sku_type,omitempty"`
	SyncGoodsOperate *int `json:"sync_goods_operate,omitempty"`
}

func (r *PddTicketGoodsUploadRequest) GetType() string { return "pdd.ticket.goods.upload" }

func (r *PddTicketGoodsUploadRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "carousel_gallery", r.CarouselGallery)
	pop.SetParam(m, "carousel_video", r.CarouselVideo)
	pop.SetParam(m, "cat_id", r.CatId)
	pop.SetParam(m, "code_mode", r.CodeMode)
	pop.SetParam(m, "detail_gallery", r.DetailGallery)
	pop.SetParam(m, "goods_commit_id", r.GoodsCommitId)
	pop.SetParam(m, "goods_desc", r.GoodsDesc)
	pop.SetParam(m, "goods_id", r.GoodsId)
	pop.SetParam(m, "goods_name", r.GoodsName)
	pop.SetParam(m, "goods_properties", r.GoodsProperties)
	pop.SetParam(m, "ignore_edit_warn", r.IgnoreEditWarn)
	pop.SetParam(m, "is_submit", r.IsSubmit)
	pop.SetParam(m, "market_price", r.MarketPrice)
	pop.SetParam(m, "out_goods_sn", r.OutGoodsSn)
	pop.SetParam(m, "reserve_limit_rule", r.ReserveLimitRule)
	pop.SetParam(m, "sku_list", r.SkuList)
	pop.SetParam(m, "sku_type", r.SkuType)
	pop.SetParam(m, "sync_goods_operate", r.SyncGoodsOperate)
	return m
}

type PddTicketGoodsUploadRequestCarouselVideoItem struct {
	FileId *int64 `json:"file_id,omitempty"`
	VideoUrl *string `json:"video_url,omitempty"`
}

type PddTicketGoodsUploadRequestGoodsPropertiesItem struct {
	ParentSpecId *int64 `json:"parent_spec_id,omitempty"`
	RefPid *int64 `json:"ref_pid,omitempty"`
	SpecId *int64 `json:"spec_id,omitempty"`
	Value *string `json:"value,omitempty"`
	ValueUnit *string `json:"value_unit,omitempty"`
	Vid *int64 `json:"vid,omitempty"`
}

type PddTicketGoodsUploadRequestSkuListItem struct {
	ChildSkus []PddTicketGoodsUploadRequestSkuListItemChildSkusItem `json:"child_skus,omitempty"`
	GroupPrice *int64 `json:"group_price,omitempty"`
	IsOnsale *int `json:"is_onsale,omitempty"`
	OutSkuSn *string `json:"out_sku_sn,omitempty"`
	QuantityDelta *int64 `json:"quantity_delta,omitempty"`
	RuleId *string `json:"rule_id,omitempty"`
	SinglePrice *int64 `json:"single_price,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	SpecIdList []*int64 `json:"spec_id_list,omitempty"`
	ThumbUrl *string `json:"thumb_url,omitempty"`
}

type PddTicketGoodsUploadRequestSkuListItemChildSkusItem struct {
	Date *string `json:"date,omitempty"`
	GroupPrice *int64 `json:"group_price,omitempty"`
	QuantityDelta *int64 `json:"quantity_delta,omitempty"`
	SinglePrice *int64 `json:"single_price,omitempty"`
}
