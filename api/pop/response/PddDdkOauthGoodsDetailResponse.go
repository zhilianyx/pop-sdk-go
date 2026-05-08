package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkOauthGoodsDetailResponse struct {
	pop.PopBaseResponse
	GoodsDetailResponse *PddDdkOauthGoodsDetailResponseGoodsDetailResponse `json:"goods_detail_response,omitempty"`
}

type PddDdkOauthGoodsDetailResponseGoodsDetailResponse struct {
	GoodsDetails []PddDdkOauthGoodsDetailResponseGoodsDetailResponseGoodsDetailsItem `json:"goods_details,omitempty"`
}

type PddDdkOauthGoodsDetailResponseGoodsDetailResponseGoodsDetailsItem struct {
	ActivityPromotionRate *int64 `json:"activity_promotion_rate,omitempty"`
	ActivityTags []*int `json:"activity_tags,omitempty"`
	BrandName *string `json:"brand_name,omitempty"`
	CashGiftAmount *int64 `json:"cash_gift_amount,omitempty"`
	CatId *int64 `json:"cat_id,omitempty"`
	CatIds []*int `json:"cat_ids,omitempty"`
	CltCpnBatchSn *string `json:"clt_cpn_batch_sn,omitempty"`
	CltCpnDiscount *int64 `json:"clt_cpn_discount,omitempty"`
	CltCpnEndTime *int64 `json:"clt_cpn_end_time,omitempty"`
	CltCpnMinAmt *int64 `json:"clt_cpn_min_amt,omitempty"`
	CltCpnQuantity *int64 `json:"clt_cpn_quantity,omitempty"`
	CltCpnRemainQuantity *int64 `json:"clt_cpn_remain_quantity,omitempty"`
	CltCpnStartTime *int64 `json:"clt_cpn_start_time,omitempty"`
	CouponDiscount *int64 `json:"coupon_discount,omitempty"`
	CouponEndTime *int64 `json:"coupon_end_time,omitempty"`
	CouponMinOrderAmount *int64 `json:"coupon_min_order_amount,omitempty"`
	CouponRemainQuantity *int64 `json:"coupon_remain_quantity,omitempty"`
	CouponStartTime *int64 `json:"coupon_start_time,omitempty"`
	CouponTotalQuantity *int64 `json:"coupon_total_quantity,omitempty"`
	CreateAt *int64 `json:"create_at,omitempty"`
	DescTxt *string `json:"desc_txt,omitempty"`
	ExtraCouponAmount *int64 `json:"extra_coupon_amount,omitempty"`
	GoodsDesc *string `json:"goods_desc,omitempty"`
	GoodsGalleryUrls []*string `json:"goods_gallery_urls,omitempty"`
	GoodsImageUrl *string `json:"goods_image_url,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsSign *string `json:"goods_sign,omitempty"`
	GoodsThumbnailUrl *string `json:"goods_thumbnail_url,omitempty"`
	HasCoupon *bool `json:"has_coupon,omitempty"`
	HasMallCoupon *bool `json:"has_mall_coupon,omitempty"`
	IsMultiGroup *bool `json:"is_multi_group,omitempty"`
	LgstTxt *string `json:"lgst_txt,omitempty"`
	MallCouponDiscountPct *int `json:"mall_coupon_discount_pct,omitempty"`
	MallCouponEndTime *int64 `json:"mall_coupon_end_time,omitempty"`
	MallCouponMaxDiscountAmount *int `json:"mall_coupon_max_discount_amount,omitempty"`
	MallCouponMinOrderAmount *int `json:"mall_coupon_min_order_amount,omitempty"`
	MallCouponRemainQuantity *int64 `json:"mall_coupon_remain_quantity,omitempty"`
	MallCouponStartTime *int64 `json:"mall_coupon_start_time,omitempty"`
	MallCouponTotalQuantity *int64 `json:"mall_coupon_total_quantity,omitempty"`
	MallCps *int `json:"mall_cps,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	MallImgUrl *string `json:"mall_img_url,omitempty"`
	MallName *string `json:"mall_name,omitempty"`
	MallSn *string `json:"mall_sn,omitempty"`
	MaterialList []PddDdkOauthGoodsDetailResponseGoodsDetailResponseGoodsDetailsItemMaterialListItem `json:"material_list,omitempty"`
	MerchantType *int `json:"merchant_type,omitempty"`
	MinGroupPrice *int64 `json:"min_group_price,omitempty"`
	MinNormalPrice *int64 `json:"min_normal_price,omitempty"`
	OnlySceneAuth *bool `json:"only_scene_auth,omitempty"`
	OptId *int64 `json:"opt_id,omitempty"`
	OptIds []*int `json:"opt_ids,omitempty"`
	OptName *string `json:"opt_name,omitempty"`
	PlanType *int `json:"plan_type,omitempty"`
	PlatformDiscountList []PddDdkOauthGoodsDetailResponseGoodsDetailResponseGoodsDetailsItemPlatformDiscountListItem `json:"platform_discount_list,omitempty"`
	PredictPromotionRate *int64 `json:"predict_promotion_rate,omitempty"`
	PromotionRate *int64 `json:"promotion_rate,omitempty"`
	SalesTip *string `json:"sales_tip,omitempty"`
	ServTxt *string `json:"serv_txt,omitempty"`
	ServiceTags []*int `json:"service_tags,omitempty"`
	ShareRate *int `json:"share_rate,omitempty"`
	SkuList []PddDdkOauthGoodsDetailResponseGoodsDetailResponseGoodsDetailsItemSkuListItem `json:"sku_list,omitempty"`
	SubsidyAmount *int `json:"subsidy_amount,omitempty"`
	SubsidyDuoAmountTenMillion *int `json:"subsidy_duo_amount_ten_million,omitempty"`
	SubsidyGoodsType *int `json:"subsidy_goods_type,omitempty"`
	SubsidyRate *int `json:"subsidy_rate,omitempty"`
	UnifiedTags []*string `json:"unified_tags,omitempty"`
	VideoUrls []*string `json:"video_urls,omitempty"`
	ZsDuoId *int64 `json:"zs_duo_id,omitempty"`
	SubsidyList []PddDdkOauthGoodsDetailResponseGoodsDetailResponseGoodsDetailsItemSubsidyListItem `json:"subsidy_list,omitempty"`
}

type PddDdkOauthGoodsDetailResponseGoodsDetailResponseGoodsDetailsItemMaterialListItem struct {
	Id *string `json:"id,omitempty"`
	ImageList []*string `json:"image_list,omitempty"`
	TextList []*string `json:"text_list,omitempty"`
	ThumbnailUrl *string `json:"thumbnail_url,omitempty"`
	Type *int `json:"type,omitempty"`
	VideoUrl *string `json:"video_url,omitempty"`
}

type PddDdkOauthGoodsDetailResponseGoodsDetailResponseGoodsDetailsItemPlatformDiscountListItem struct {
	CouponAmount *int64 `json:"coupon_amount,omitempty"`
	CouponThreshold *int64 `json:"coupon_threshold,omitempty"`
	DiscountType *int `json:"discount_type,omitempty"`
}

type PddDdkOauthGoodsDetailResponseGoodsDetailResponseGoodsDetailsItemSkuListItem struct {
	CouponAmount *int64 `json:"coupon_amount,omitempty"`
	IsOnsale *int `json:"is_onsale,omitempty"`
	IsTenBillionConsumptionCoupon *bool `json:"is_ten_billion_consumption_coupon,omitempty"`
	JinbaoGoodsPrice *int64 `json:"jinbao_goods_price,omitempty"`
	MinGroupPrice *int64 `json:"min_group_price,omitempty"`
	SkuThumbUrl *string `json:"sku_thumb_url,omitempty"`
	SpecList []PddDdkOauthGoodsDetailResponseGoodsDetailResponseGoodsDetailsItemSkuListItemSpecListItem `json:"spec_list,omitempty"`
}

type PddDdkOauthGoodsDetailResponseGoodsDetailResponseGoodsDetailsItemSkuListItemSpecListItem struct {
	Note *string `json:"note,omitempty"`
	ParentSpecId *int64 `json:"parent_spec_id,omitempty"`
	ParentSpecValue *string `json:"parent_spec_value,omitempty"`
	SpecId *int64 `json:"spec_id,omitempty"`
	SpecValue *string `json:"spec_value,omitempty"`
}

type PddDdkOauthGoodsDetailResponseGoodsDetailResponseGoodsDetailsItemSubsidyListItem struct {
	SubsidyType *int `json:"subsidy_type,omitempty"`
	SubsidyAmount *int64 `json:"subsidy_amount,omitempty"`
	SubsidyRate *int `json:"subsidy_rate,omitempty"`
}
