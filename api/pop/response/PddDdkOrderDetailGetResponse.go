package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkOrderDetailGetResponse struct {
	pop.PopBaseResponse
	OrderDetailResponse *PddDdkOrderDetailGetResponseOrderDetailResponse `json:"order_detail_response,omitempty"`
}

type PddDdkOrderDetailGetResponseOrderDetailResponse struct {
	ActivityTags []*int `json:"activity_tags,omitempty"`
	AuthDuoId *int64 `json:"auth_duo_id,omitempty"`
	BandanRiskConsult *int `json:"bandan_risk_consult,omitempty"`
	BatchNo *string `json:"batch_no,omitempty"`
	CashGiftId *int64 `json:"cash_gift_id,omitempty"`
	CatIds []*int64 `json:"cat_ids,omitempty"`
	CpaNew *int `json:"cpa_new,omitempty"`
	CpsLevel *int `json:"cps_level,omitempty"`
	CpsSign *string `json:"cps_sign,omitempty"`
	CustomParameters *string `json:"custom_parameters,omitempty"`
	DuoIdServiceFee *int64 `json:"duo_id_service_fee,omitempty"`
	FailReason *string `json:"fail_reason,omitempty"`
	GoodsCategoryName *string `json:"goods_category_name,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsPrice *int64 `json:"goods_price,omitempty"`
	GoodsQuantity *int64 `json:"goods_quantity,omitempty"`
	GoodsSign *string `json:"goods_sign,omitempty"`
	GoodsThumbnailUrl *string `json:"goods_thumbnail_url,omitempty"`
	GroupId *int64 `json:"group_id,omitempty"`
	InTenMillionSubsidyQuota *int `json:"in_ten_million_subsidy_quota,omitempty"`
	IsDirect *int `json:"is_direct,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	MallName *string `json:"mall_name,omitempty"`
	NoSubsidyReason *string `json:"no_subsidy_reason,omitempty"`
	NotInTenMillionSubsidyQuotaReason *string `json:"not_in_ten_million_subsidy_quota_reason,omitempty"`
	OrderAmount *int64 `json:"order_amount,omitempty"`
	OrderCreateTime *int64 `json:"order_create_time,omitempty"`
	OrderGroupSuccessTime *int64 `json:"order_group_success_time,omitempty"`
	OrderModifyAt *int64 `json:"order_modify_at,omitempty"`
	OrderPayTime *int64 `json:"order_pay_time,omitempty"`
	OrderReceiveTime *int64 `json:"order_receive_time,omitempty"`
	OrderSettleTime *int64 `json:"order_settle_time,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	OrderStatus *int `json:"order_status,omitempty"`
	OrderStatusDesc *string `json:"order_status_desc,omitempty"`
	OrderVerifyTime *int64 `json:"order_verify_time,omitempty"`
	Pid *string `json:"pid,omitempty"`
	PlatformDiscount *int64 `json:"platform_discount,omitempty"`
	PointTime *int64 `json:"point_time,omitempty"`
	PriceCompareStatus *int `json:"price_compare_status,omitempty"`
	PromotionAmount *int64 `json:"promotion_amount,omitempty"`
	PromotionRate *int64 `json:"promotion_rate,omitempty"`
	RedPacketType *int `json:"red_packet_type,omitempty"`
	ReturnStatus *int `json:"return_status,omitempty"`
	SepDuoId *int64 `json:"sep_duo_id,omitempty"`
	SepMarketFee *int `json:"sep_market_fee,omitempty"`
	SepParameters *string `json:"sep_parameters,omitempty"`
	SepPid *string `json:"sep_pid,omitempty"`
	SepRate *int `json:"sep_rate,omitempty"`
	ShareAmount *int `json:"share_amount,omitempty"`
	ShareRate *int `json:"share_rate,omitempty"`
	SkuIdCode *string `json:"sku_id_code,omitempty"`
	SubsidyAmount *int `json:"subsidy_amount,omitempty"`
	SubsidyDuoAmountLevel *int `json:"subsidy_duo_amount_level,omitempty"`
	SubsidyDuoAmountTenMillion *int `json:"subsidy_duo_amount_ten_million,omitempty"`
	SubsidyList []PddDdkOrderDetailGetResponseOrderDetailResponseSubsidyListItem `json:"subsidy_list,omitempty"`
	SubsidyOrderRemark *string `json:"subsidy_order_remark,omitempty"`
	SubsidyType *int `json:"subsidy_type,omitempty"`
	Type *int `json:"type,omitempty"`
	UrlLastGenerateTime *int64 `json:"url_last_generate_time,omitempty"`
	ZsDuoId *int64 `json:"zs_duo_id,omitempty"`
}

type PddDdkOrderDetailGetResponseOrderDetailResponseSubsidyListItem struct {
	SubsidyAmount *int64 `json:"subsidy_amount,omitempty"`
	SubsidyOrderRemark *string `json:"subsidy_order_remark,omitempty"`
	SubsidyType *int `json:"subsidy_type,omitempty"`
}
