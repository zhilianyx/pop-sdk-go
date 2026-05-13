package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkOauthGoodsRecommendGetResponse struct {
	pop.PopBaseResponse
	GoodsBasicDetailResponse *PddDdkOauthGoodsRecommendGetResponseGoodsBasicDetailResponse `json:"goods_basic_detail_response,omitempty"`
}

type PddDdkOauthGoodsRecommendGetResponseGoodsBasicDetailResponse struct {
	List []PddDdkOauthGoodsRecommendGetResponseGoodsBasicDetailResponseListItem `json:"list,omitempty"`
	ListId *string `json:"list_id,omitempty"`
	SearchId *string `json:"search_id,omitempty"`
	Total *int `json:"total,omitempty"`
}

type PddDdkOauthGoodsRecommendGetResponseGoodsBasicDetailResponseListItem struct {
	ActivityPromotionRate *int64 `json:"activity_promotion_rate,omitempty"`
	ActivityTags []*int `json:"activity_tags,omitempty"`
	BrandName *string `json:"brand_name,omitempty"`
	CashGiftAmount *int64 `json:"cash_gift_amount,omitempty"`
	CatId *string `json:"cat_id,omitempty"`
	CatIds []*int64 `json:"cat_ids,omitempty"`
	CouponDiscount *int64 `json:"coupon_discount,omitempty"`
	CouponEndTime *int64 `json:"coupon_end_time,omitempty"`
	CouponMinOrderAmount *int64 `json:"coupon_min_order_amount,omitempty"`
	CouponPrice *int64 `json:"coupon_price,omitempty"`
	CouponRemainQuantity *int64 `json:"coupon_remain_quantity,omitempty"`
	CouponStartTime *int64 `json:"coupon_start_time,omitempty"`
	CouponTotalQuantity *int64 `json:"coupon_total_quantity,omitempty"`
	CreateAt *int64 `json:"create_at,omitempty"`
	DescTxt *string `json:"desc_txt,omitempty"`
	ExtraCouponAmount *int64 `json:"extra_coupon_amount,omitempty"`
	GoodsDesc *string `json:"goods_desc,omitempty"`
	GoodsImageUrl *string `json:"goods_image_url,omitempty"`
	GoodsLabels []*int `json:"goods_labels,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsRate *int64 `json:"goods_rate,omitempty"`
	GoodsSign *string `json:"goods_sign,omitempty"`
	GoodsThumbnailUrl *string `json:"goods_thumbnail_url,omitempty"`
	GoodsType *int `json:"goods_type,omitempty"`
	HasCoupon *bool `json:"has_coupon,omitempty"`
	HasMaterial *bool `json:"has_material,omitempty"`
	LgstTxt *string `json:"lgst_txt,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	MallName *string `json:"mall_name,omitempty"`
	MallSn *string `json:"mall_sn,omitempty"`
	MarketFee *int64 `json:"market_fee,omitempty"`
	MerchantType *string `json:"merchant_type,omitempty"`
	MinGroupPrice *int64 `json:"min_group_price,omitempty"`
	MinNormalPrice *int64 `json:"min_normal_price,omitempty"`
	OptId *string `json:"opt_id,omitempty"`
	OptIds []*int64 `json:"opt_ids,omitempty"`
	OptName *string `json:"opt_name,omitempty"`
	PlatformDiscountList []PddDdkOauthGoodsRecommendGetResponseGoodsBasicDetailResponseListItemPlatformDiscountListItem `json:"platform_discount_list,omitempty"`
	PredictPromotionRate *int64 `json:"predict_promotion_rate,omitempty"`
	PromotionRate *int64 `json:"promotion_rate,omitempty"`
	QrCodeImageUrl *string `json:"qr_code_image_url,omitempty"`
	RealtimeSalesTip *string `json:"realtime_sales_tip,omitempty"`
	SalesTip *string `json:"sales_tip,omitempty"`
	SearchId *string `json:"search_id,omitempty"`
	ServTxt *string `json:"serv_txt,omitempty"`
	ShareDesc *string `json:"share_desc,omitempty"`
	ShareRate *int `json:"share_rate,omitempty"`
	SubsidyAmount *int `json:"subsidy_amount,omitempty"`
	SubsidyDuoAmountTenMillion *int `json:"subsidy_duo_amount_ten_million,omitempty"`
	SubsidyGoodsType *int `json:"subsidy_goods_type,omitempty"`
	SubsidyRate *int `json:"subsidy_rate,omitempty"`
	UnifiedTags []*string `json:"unified_tags,omitempty"`
	SubsidyList []PddDdkOauthGoodsRecommendGetResponseGoodsBasicDetailResponseListItemSubsidyListItem `json:"subsidy_list,omitempty"`
}

type PddDdkOauthGoodsRecommendGetResponseGoodsBasicDetailResponseListItemPlatformDiscountListItem struct {
	CouponAmount *int64 `json:"coupon_amount,omitempty"`
	CouponThreshold *int64 `json:"coupon_threshold,omitempty"`
	DiscountType *int `json:"discount_type,omitempty"`
}

type PddDdkOauthGoodsRecommendGetResponseGoodsBasicDetailResponseListItemSubsidyListItem struct {
	SubsidyType *int `json:"subsidy_type,omitempty"`
	SubsidyAmount *int64 `json:"subsidy_amount,omitempty"`
	SubsidyRate *int `json:"subsidy_rate,omitempty"`
}
