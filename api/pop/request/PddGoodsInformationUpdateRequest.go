package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsInformationUpdateRequest struct {
	pop.BaseRequest
	AutoFillSpuProperty *bool `json:"auto_fill_spu_property,omitempty"`
	BadFruitClaim *int `json:"bad_fruit_claim,omitempty"`
	BuyLimit *int64 `json:"buy_limit,omitempty"`
	CarouselGallery []*string `json:"carousel_gallery,omitempty"`
	CarouselVideo []PddGoodsInformationUpdateRequestCarouselVideoItem `json:"carousel_video,omitempty"`
	CarouselVideoUrl *string `json:"carousel_video_url,omitempty"`
	CatId *int64 `json:"cat_id,omitempty"`
	CostTemplateId *int64 `json:"cost_template_id,omitempty"`
	CountryId *int `json:"country_id,omitempty"`
	CustomerNum *int `json:"customer_num,omitempty"`
	Customs *string `json:"customs,omitempty"`
	DeliveryOneDay *int `json:"delivery_one_day,omitempty"`
	DeliveryType *int `json:"delivery_type,omitempty"`
	DetailGallery []*string `json:"detail_gallery,omitempty"`
	ElecGoodsAttributes *PddGoodsInformationUpdateRequestElecGoodsAttributes `json:"elec_goods_attributes,omitempty"`
	GoodsDesc *string `json:"goods_desc,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsProperties []PddGoodsInformationUpdateRequestGoodsPropertiesItem `json:"goods_properties,omitempty"`
	GoodsTradeAttr *PddGoodsInformationUpdateRequestGoodsTradeAttr `json:"goods_trade_attr,omitempty"`
	GoodsTravelAttr *PddGoodsInformationUpdateRequestGoodsTravelAttr `json:"goods_travel_attr,omitempty"`
	GoodsType *int `json:"goods_type,omitempty"`
	IgnoreEditWarn *bool `json:"ignore_edit_warn,omitempty"`
	ImageUrl *string `json:"image_url,omitempty"`
	InvoiceStatus *int `json:"invoice_status,omitempty"`
	IsCustoms *bool `json:"is_customs,omitempty"`
	IsFolt *bool `json:"is_folt,omitempty"`
	IsGroupPreSale *int `json:"is_group_pre_sale,omitempty"`
	IsPreSale *bool `json:"is_pre_sale,omitempty"`
	IsRefundable *bool `json:"is_refundable,omitempty"`
	IsSkuPreSale *int `json:"is_sku_pre_sale,omitempty"`
	LackOfWeightClaim *int `json:"lack_of_weight_claim,omitempty"`
	LocalServiceIdList []*int `json:"local_service_id_list,omitempty"`
	MaiJiaZiTi *string `json:"mai_jia_zi_ti,omitempty"`
	MarketPrice *int64 `json:"market_price,omitempty"`
	OperateType *int `json:"operate_type,omitempty"`
	OrderLimit *int64 `json:"order_limit,omitempty"`
	OriginCountryId *int `json:"origin_country_id,omitempty"`
	OutGoodsId *string `json:"out_goods_id,omitempty"`
	OutSourceGoodsId *string `json:"out_source_goods_id,omitempty"`
	OutSourceType *int `json:"out_source_type,omitempty"`
	OverseaGoods *PddGoodsInformationUpdateRequestOverseaGoods `json:"oversea_goods,omitempty"`
	OverseaType *int `json:"oversea_type,omitempty"`
	PreSaleTime *int64 `json:"pre_sale_time,omitempty"`
	PrivacyDelivery *int `json:"privacy_delivery,omitempty"`
	QuanGuoLianBao *int `json:"quan_guo_lian_bao,omitempty"`
	SecondHand *bool `json:"second_hand,omitempty"`
	ShangMenAnZhuang *string `json:"shang_men_an_zhuang,omitempty"`
	ShipmentLimitSecond *int64 `json:"shipment_limit_second,omitempty"`
	ShopGroupId *int64 `json:"shop_group_id,omitempty"`
	SizeSpecId *int64 `json:"size_spec_id,omitempty"`
	SkuList []PddGoodsInformationUpdateRequestSkuListItem `json:"sku_list,omitempty"`
	SkuType *int `json:"sku_type,omitempty"`
	SongHuoAnZhuang *string `json:"song_huo_an_zhuang,omitempty"`
	SongHuoRuHu *string `json:"song_huo_ru_hu,omitempty"`
	SyncGoodsOperate *int `json:"sync_goods_operate,omitempty"`
	TinyName *string `json:"tiny_name,omitempty"`
	TwoPiecesDiscount *int `json:"two_pieces_discount,omitempty"`
	Warehouse *string `json:"warehouse,omitempty"`
	WarmTips *string `json:"warm_tips,omitempty"`
	ZhiHuanBuXiu *int `json:"zhi_huan_bu_xiu,omitempty"`
	MedicalDeviceCertificateGallery []*string `json:"medical_device_certificate_gallery,omitempty"`
	MedicalDeviceConfirm *int `json:"medical_device_confirm,omitempty"`
}

func (r *PddGoodsInformationUpdateRequest) GetType() string { return "pdd.goods.information.update" }

func (r *PddGoodsInformationUpdateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "auto_fill_spu_property", r.AutoFillSpuProperty)
	pop.SetParam(m, "bad_fruit_claim", r.BadFruitClaim)
	pop.SetParam(m, "buy_limit", r.BuyLimit)
	pop.SetParam(m, "carousel_gallery", r.CarouselGallery)
	pop.SetParam(m, "carousel_video", r.CarouselVideo)
	pop.SetParam(m, "carousel_video_url", r.CarouselVideoUrl)
	pop.SetParam(m, "cat_id", r.CatId)
	pop.SetParam(m, "cost_template_id", r.CostTemplateId)
	pop.SetParam(m, "country_id", r.CountryId)
	pop.SetParam(m, "customer_num", r.CustomerNum)
	pop.SetParam(m, "customs", r.Customs)
	pop.SetParam(m, "delivery_one_day", r.DeliveryOneDay)
	pop.SetParam(m, "delivery_type", r.DeliveryType)
	pop.SetParam(m, "detail_gallery", r.DetailGallery)
	pop.SetParam(m, "elec_goods_attributes", r.ElecGoodsAttributes)
	pop.SetParam(m, "goods_desc", r.GoodsDesc)
	pop.SetParam(m, "goods_id", r.GoodsId)
	pop.SetParam(m, "goods_name", r.GoodsName)
	pop.SetParam(m, "goods_properties", r.GoodsProperties)
	pop.SetParam(m, "goods_trade_attr", r.GoodsTradeAttr)
	pop.SetParam(m, "goods_travel_attr", r.GoodsTravelAttr)
	pop.SetParam(m, "goods_type", r.GoodsType)
	pop.SetParam(m, "ignore_edit_warn", r.IgnoreEditWarn)
	pop.SetParam(m, "image_url", r.ImageUrl)
	pop.SetParam(m, "invoice_status", r.InvoiceStatus)
	pop.SetParam(m, "is_customs", r.IsCustoms)
	pop.SetParam(m, "is_folt", r.IsFolt)
	pop.SetParam(m, "is_group_pre_sale", r.IsGroupPreSale)
	pop.SetParam(m, "is_pre_sale", r.IsPreSale)
	pop.SetParam(m, "is_refundable", r.IsRefundable)
	pop.SetParam(m, "is_sku_pre_sale", r.IsSkuPreSale)
	pop.SetParam(m, "lack_of_weight_claim", r.LackOfWeightClaim)
	pop.SetParam(m, "local_service_id_list", r.LocalServiceIdList)
	pop.SetParam(m, "mai_jia_zi_ti", r.MaiJiaZiTi)
	pop.SetParam(m, "market_price", r.MarketPrice)
	pop.SetParam(m, "operate_type", r.OperateType)
	pop.SetParam(m, "order_limit", r.OrderLimit)
	pop.SetParam(m, "origin_country_id", r.OriginCountryId)
	pop.SetParam(m, "out_goods_id", r.OutGoodsId)
	pop.SetParam(m, "out_source_goods_id", r.OutSourceGoodsId)
	pop.SetParam(m, "out_source_type", r.OutSourceType)
	pop.SetParam(m, "oversea_goods", r.OverseaGoods)
	pop.SetParam(m, "oversea_type", r.OverseaType)
	pop.SetParam(m, "pre_sale_time", r.PreSaleTime)
	pop.SetParam(m, "privacy_delivery", r.PrivacyDelivery)
	pop.SetParam(m, "quan_guo_lian_bao", r.QuanGuoLianBao)
	pop.SetParam(m, "second_hand", r.SecondHand)
	pop.SetParam(m, "shang_men_an_zhuang", r.ShangMenAnZhuang)
	pop.SetParam(m, "shipment_limit_second", r.ShipmentLimitSecond)
	pop.SetParam(m, "shop_group_id", r.ShopGroupId)
	pop.SetParam(m, "size_spec_id", r.SizeSpecId)
	pop.SetParam(m, "sku_list", r.SkuList)
	pop.SetParam(m, "sku_type", r.SkuType)
	pop.SetParam(m, "song_huo_an_zhuang", r.SongHuoAnZhuang)
	pop.SetParam(m, "song_huo_ru_hu", r.SongHuoRuHu)
	pop.SetParam(m, "sync_goods_operate", r.SyncGoodsOperate)
	pop.SetParam(m, "tiny_name", r.TinyName)
	pop.SetParam(m, "two_pieces_discount", r.TwoPiecesDiscount)
	pop.SetParam(m, "warehouse", r.Warehouse)
	pop.SetParam(m, "warm_tips", r.WarmTips)
	pop.SetParam(m, "zhi_huan_bu_xiu", r.ZhiHuanBuXiu)
	pop.SetParam(m, "medical_device_certificate_gallery", r.MedicalDeviceCertificateGallery)
	pop.SetParam(m, "medical_device_confirm", r.MedicalDeviceConfirm)
	return m
}

type PddGoodsInformationUpdateRequestCarouselVideoItem struct {
	FileId *int64 `json:"file_id,omitempty"`
	VideoUrl *string `json:"video_url,omitempty"`
}

type PddGoodsInformationUpdateRequestElecGoodsAttributes struct {
	BeginTime *int64 `json:"begin_time,omitempty"`
	DaysTime *int `json:"days_time,omitempty"`
	EndTime *int64 `json:"end_time,omitempty"`
	TimeType *int `json:"time_type,omitempty"`
}

type PddGoodsInformationUpdateRequestGoodsPropertiesItem struct {
	GroupId *int `json:"group_id,omitempty"`
	ImgUrl *string `json:"img_url,omitempty"`
	Note *string `json:"note,omitempty"`
	ParentSpecId *int64 `json:"parent_spec_id,omitempty"`
	RefPid *int64 `json:"ref_pid,omitempty"`
	SpecId *int64 `json:"spec_id,omitempty"`
	TableInfo *PddGoodsInformationUpdateRequestGoodsPropertiesItemTableInfo `json:"table_info,omitempty"`
	TemplatePid *int64 `json:"template_pid,omitempty"`
	Value *string `json:"value,omitempty"`
	ValueUnit *string `json:"value_unit,omitempty"`
	Vid *int64 `json:"vid,omitempty"`
}

type PddGoodsInformationUpdateRequestGoodsPropertiesItemTableInfo struct {
	TableValueList []PddGoodsInformationUpdateRequestGoodsPropertiesItemTableInfoTableValueListItem `json:"table_value_list,omitempty"`
}

type PddGoodsInformationUpdateRequestGoodsPropertiesItemTableInfoTableValueListItem struct {
	ColumnType *int `json:"column_type,omitempty"`
	Unit *string `json:"unit,omitempty"`
	Value *string `json:"value,omitempty"`
}

type PddGoodsInformationUpdateRequestGoodsTradeAttr struct {
	AdvancesDays *int `json:"advances_days,omitempty"`
	BookingNotes *PddGoodsInformationUpdateRequestGoodsTradeAttrBookingNotes `json:"booking_notes,omitempty"`
	LifeSpan *int `json:"life_span,omitempty"`
}

type PddGoodsInformationUpdateRequestGoodsTradeAttrBookingNotes struct {
	Url *string `json:"url,omitempty"`
}

type PddGoodsInformationUpdateRequestGoodsTravelAttr struct {
	NeedTourist *bool `json:"need_tourist,omitempty"`
	Type *int `json:"type,omitempty"`
}

type PddGoodsInformationUpdateRequestOverseaGoods struct {
	BondedWarehouseKey *string `json:"bonded_warehouse_key,omitempty"`
	ConsumptionTaxRate *int `json:"consumption_tax_rate,omitempty"`
	CustomsBroker *string `json:"customs_broker,omitempty"`
	HsCode *string `json:"hs_code,omitempty"`
	ValueAddedTaxRate *int `json:"value_added_tax_rate,omitempty"`
}

type PddGoodsInformationUpdateRequestSkuListItem struct {
	IsOnsale *int `json:"is_onsale,omitempty"`
	Length *int64 `json:"length,omitempty"`
	LimitQuantity *int64 `json:"limit_quantity,omitempty"`
	MultiPrice *int64 `json:"multi_price,omitempty"`
	OutSkuSn *string `json:"out_sku_sn,omitempty"`
	OutSourceSkuId *string `json:"out_source_sku_id,omitempty"`
	OverseaSku *PddGoodsInformationUpdateRequestSkuListItemOverseaSku `json:"oversea_sku,omitempty"`
	Price *int64 `json:"price,omitempty"`
	Quantity *int64 `json:"quantity,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	SkuPreSaleTime *int `json:"sku_pre_sale_time,omitempty"`
	SkuProperties []PddGoodsInformationUpdateRequestSkuListItemSkuPropertiesItem `json:"sku_properties,omitempty"`
	SpecIdList *string `json:"spec_id_list,omitempty"`
	ThumbUrl *string `json:"thumb_url,omitempty"`
	Weight *int64 `json:"weight,omitempty"`
}

type PddGoodsInformationUpdateRequestSkuListItemOverseaSku struct {
	MeasurementCode *string `json:"measurement_code,omitempty"`
	Specifications *string `json:"specifications,omitempty"`
	Taxation *int `json:"taxation,omitempty"`
}

type PddGoodsInformationUpdateRequestSkuListItemSkuPropertiesItem struct {
	Punit *string `json:"punit,omitempty"`
	RefPid *int64 `json:"ref_pid,omitempty"`
	Value *string `json:"value,omitempty"`
	Vid *int64 `json:"vid,omitempty"`
}
