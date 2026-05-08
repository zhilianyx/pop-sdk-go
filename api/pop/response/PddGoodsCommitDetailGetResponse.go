package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsCommitDetailGetResponse struct {
	pop.PopBaseResponse
	GoodsCommitDetailResponse *PddGoodsCommitDetailGetResponseGoodsCommitDetailResponse `json:"goods_commit_detail_response,omitempty"`
}

type PddGoodsCommitDetailGetResponseGoodsCommitDetailResponse struct {
	BadFruitClaim *int `json:"bad_fruit_claim,omitempty"`
	BuyLimit *int64 `json:"buy_limit,omitempty"`
	CarouselGalleryList []*string `json:"carousel_gallery_list,omitempty"`
	CarouselVideo []PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseCarouselVideoItem `json:"carousel_video,omitempty"`
	CarouselVideoUrl *int `json:"carousel_video_url,omitempty"`
	CatId *int64 `json:"cat_id,omitempty"`
	CommitMessage *string `json:"commit_message,omitempty"`
	CostTemplateId *int64 `json:"cost_template_id,omitempty"`
	CountryId *int64 `json:"country_id,omitempty"`
	CustomerNum *int64 `json:"customer_num,omitempty"`
	Customs *string `json:"customs,omitempty"`
	Deleted *int `json:"deleted,omitempty"`
	DeliveryOneDay *int `json:"delivery_one_day,omitempty"`
	DeliveryType *int `json:"delivery_type,omitempty"`
	DetailGalleryList []*string `json:"detail_gallery_list,omitempty"`
	ElecGoodsAttributes *PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseElecGoodsAttributes `json:"elec_goods_attributes,omitempty"`
	GoodsCommitId *int64 `json:"goods_commit_id,omitempty"`
	GoodsDesc *string `json:"goods_desc,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsPropertyList []PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseGoodsPropertyListItem `json:"goods_property_list,omitempty"`
	GoodsStatus *int `json:"goods_status,omitempty"`
	GoodsTradeAttr *PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseGoodsTradeAttr `json:"goods_trade_attr,omitempty"`
	GoodsTravelAttr *PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseGoodsTravelAttr `json:"goods_travel_attr,omitempty"`
	GoodsType *int `json:"goods_type,omitempty"`
	ImageUrl *string `json:"image_url,omitempty"`
	InvoiceStatus *int `json:"invoice_status,omitempty"`
	IsCustoms *int `json:"is_customs,omitempty"`
	IsFolt *int `json:"is_folt,omitempty"`
	IsGroupPreSale *int `json:"is_group_pre_sale,omitempty"`
	IsPreSale *int `json:"is_pre_sale,omitempty"`
	IsRefundable *int `json:"is_refundable,omitempty"`
	IsSkuPreSale *int `json:"is_sku_pre_sale,omitempty"`
	LackOfWeightClaim *int `json:"lack_of_weight_claim,omitempty"`
	LocalServiceIdList []*int `json:"local_service_id_list,omitempty"`
	MaiJiaZiTi *string `json:"mai_jia_zi_ti,omitempty"`
	MarketPrice *int64 `json:"market_price,omitempty"`
	OrderLimit *int64 `json:"order_limit,omitempty"`
	OriginCountryId *int `json:"origin_country_id,omitempty"`
	OutSourceGoodsId *string `json:"out_source_goods_id,omitempty"`
	OutSourceType *int `json:"out_source_type,omitempty"`
	OuterGoodsId *string `json:"outer_goods_id,omitempty"`
	OverseaGoods *PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseOverseaGoods `json:"oversea_goods,omitempty"`
	OverseaType *int `json:"oversea_type,omitempty"`
	PreSaleTime *int64 `json:"pre_sale_time,omitempty"`
	PrivacyDelivery *int `json:"privacy_delivery,omitempty"`
	QuanGuoLianBao *int `json:"quan_guo_lian_bao,omitempty"`
	SecondHand *int `json:"second_hand,omitempty"`
	ShangMenAnZhuang *string `json:"shang_men_an_zhuang,omitempty"`
	ShipmentLimitSecond *int64 `json:"shipment_limit_second,omitempty"`
	ShopGroupId *int64 `json:"shop_group_id,omitempty"`
	ShopGroupName *string `json:"shop_group_name,omitempty"`
	SkuList []PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseSkuListItem `json:"sku_list,omitempty"`
	SkuType *int `json:"sku_type,omitempty"`
	SongHuoAnZhuang *string `json:"song_huo_an_zhuang,omitempty"`
	SongHuoRuHu *string `json:"song_huo_ru_hu,omitempty"`
	TinyName *string `json:"tiny_name,omitempty"`
	TwoPiecesDiscount *int `json:"two_pieces_discount,omitempty"`
	Warehouse *string `json:"warehouse,omitempty"`
	WarmTips *string `json:"warm_tips,omitempty"`
	ZhiHuanBuXiu *int `json:"zhi_huan_bu_xiu,omitempty"`
}

type PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseCarouselVideoItem struct {
	FileId *int64 `json:"file_id,omitempty"`
	VideoUrl *string `json:"video_url,omitempty"`
}

type PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseElecGoodsAttributes struct {
	BeginTime *int64 `json:"begin_time,omitempty"`
	DaysTime *int `json:"days_time,omitempty"`
	EndTime *int64 `json:"end_time,omitempty"`
	TimeType *int `json:"time_type,omitempty"`
}

type PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseGoodsPropertyListItem struct {
	GroupId *int `json:"group_id,omitempty"`
	ImgUrl *string `json:"img_url,omitempty"`
	Note *string `json:"note,omitempty"`
	ParentSpecId *int64 `json:"parent_spec_id,omitempty"`
	Punit *string `json:"punit,omitempty"`
	RefPid *int64 `json:"ref_pid,omitempty"`
	SpecId *int64 `json:"spec_id,omitempty"`
	TableInfo *PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseGoodsPropertyListItemTableInfo `json:"table_info,omitempty"`
	TemplatePid *int64 `json:"template_pid,omitempty"`
	Vid *int64 `json:"vid,omitempty"`
	Vvalue *string `json:"vvalue,omitempty"`
}

type PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseGoodsPropertyListItemTableInfo struct {
	TableValueList []PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseGoodsPropertyListItemTableInfoTableValueListItem `json:"table_value_list,omitempty"`
}

type PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseGoodsPropertyListItemTableInfoTableValueListItem struct {
	ColumnType *int `json:"column_type,omitempty"`
	Unit *string `json:"unit,omitempty"`
	Value *string `json:"value,omitempty"`
}

type PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseGoodsTradeAttr struct {
	AdvancesDays *int `json:"advances_days,omitempty"`
	LifeSpan *int `json:"life_span,omitempty"`
}

type PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseGoodsTravelAttr struct {
	NeedTourist *bool `json:"need_tourist,omitempty"`
	Type *int `json:"type,omitempty"`
}

type PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseOverseaGoods struct {
	BondedWarehouseKey *string `json:"bonded_warehouse_key,omitempty"`
	ConsumptionTaxRate *int `json:"consumption_tax_rate,omitempty"`
	CustomsBroker *string `json:"customs_broker,omitempty"`
	HsCode *string `json:"hs_code,omitempty"`
	ValueAddedTaxRate *int `json:"value_added_tax_rate,omitempty"`
}

type PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseSkuListItem struct {
	IsOnsale *int `json:"is_onsale,omitempty"`
	Lengtj *int64 `json:"lengtj,omitempty"`
	LimitQuantity *int64 `json:"limit_quantity,omitempty"`
	MultiPrice *int64 `json:"multi_price,omitempty"`
	OutSkuSn *string `json:"out_sku_sn,omitempty"`
	OutSourceSkuId *string `json:"out_source_sku_id,omitempty"`
	OverseaSku *PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseSkuListItemOverseaSku `json:"oversea_sku,omitempty"`
	Price *int64 `json:"price,omitempty"`
	Quantity *int64 `json:"quantity,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	SkuPreSaleTime *int `json:"sku_pre_sale_time,omitempty"`
	SkuPropertyList []PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseSkuListItemSkuPropertyListItem `json:"sku_property_list,omitempty"`
	Spec []PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseSkuListItemSpecItem `json:"spec,omitempty"`
	ThumbUrl *string `json:"thumb_url,omitempty"`
	Weight *int64 `json:"weight,omitempty"`
}

type PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseSkuListItemOverseaSku struct {
	MeasurementCode *string `json:"measurement_code,omitempty"`
	Specifications *string `json:"specifications,omitempty"`
	Taxation *int `json:"taxation,omitempty"`
}

type PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseSkuListItemSkuPropertyListItem struct {
	Punit *string `json:"punit,omitempty"`
	RefPid *int64 `json:"ref_pid,omitempty"`
	Value *string `json:"value,omitempty"`
	Vid *int64 `json:"vid,omitempty"`
}

type PddGoodsCommitDetailGetResponseGoodsCommitDetailResponseSkuListItemSpecItem struct {
	ParentId *int64 `json:"parent_id,omitempty"`
	ParentName *string `json:"parent_name,omitempty"`
	SpecId *int64 `json:"spec_id,omitempty"`
	SpecName *string `json:"spec_name,omitempty"`
	SpecNote *string `json:"spec_note,omitempty"`
}
