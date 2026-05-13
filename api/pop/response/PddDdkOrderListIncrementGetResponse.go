package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkOrderListIncrementGetResponse struct {
	pop.PopBaseResponse
	OrderListGetResponse *PddDdkOrderListIncrementGetResponseOrderListGetResponse `json:"order_list_get_response,omitempty"`
}

type PddDdkOrderListIncrementGetResponseOrderListGetResponse struct {
	OrderList []PddDdkOrderListIncrementGetResponseOrderListGetResponseOrderListItem `json:"order_list,omitempty"`
	TotalCount *int64 `json:"total_count,omitempty"`
}

type PddDdkOrderListIncrementGetResponseOrderListGetResponseOrderListItem struct {
	ActivityTags []*int `json:"activity_tags,omitempty"`
	AuthDuoId *int64 `json:"auth_duo_id,omitempty"`
	BandanRiskConsult *int `json:"bandan_risk_consult,omitempty"`
	BatchNo *string `json:"batch_no,omitempty"`
	CashGiftId *int64 `json:"cash_gift_id,omitempty"`
	CatIds []*int64 `json:"cat_ids,omitempty"`
	CpaNew *int `json:"cpa_new,omitempty"`
	CpsLevel *int `json:"cps_level,omitempty"`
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
	OrderId *string `json:"order_id,omitempty"`
	OrderModifyAt *int64 `json:"order_modify_at,omitempty"`
	OrderPayTime *int64 `json:"order_pay_time,omitempty"`
	OrderReceiveTime *int64 `json:"order_receive_time,omitempty"`
	OrderSettleTime *int64 `json:"order_settle_time,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	OrderStatus *int `json:"order_status,omitempty"`
	OrderStatusDesc *string `json:"order_status_desc,omitempty"`
	OrderVerifyTime *int64 `json:"order_verify_time,omitempty"`
	PId *string `json:"p_id,omitempty"`
	PlatformDiscount *int64 `json:"platform_discount,omitempty"`
	PriceCompareStatus *int `json:"price_compare_status,omitempty"`
	PromotionAmount *int64 `json:"promotion_amount,omitempty"`
	PromotionRate *int64 `json:"promotion_rate,omitempty"`
	RedPacketType *int `json:"red_packet_type,omitempty"`
	SepDuoId *int64 `json:"sep_duo_id,omitempty"`
	SepMarketFee *int `json:"sep_market_fee,omitempty"`
	SepParameters *string `json:"sep_parameters,omitempty"`
	SepPid *string `json:"sep_pid,omitempty"`
	SepRate *int `json:"sep_rate,omitempty"`
	ShareAmount *int `json:"share_amount,omitempty"`
	ShareRate *int `json:"share_rate,omitempty"`
	SubsidyAmount *int `json:"subsidy_amount,omitempty"`
	SubsidyDuoAmountLevel *int `json:"subsidy_duo_amount_level,omitempty"`
	SubsidyDuoAmountTenMillion *int `json:"subsidy_duo_amount_ten_million,omitempty"`
	SubsidyList []PddDdkOrderListIncrementGetResponseOrderListGetResponseOrderListItemSubsidyListItem `json:"subsidy_list,omitempty"`
	SubsidyOrderRemark *string `json:"subsidy_order_remark,omitempty"`
	SubsidyType *int `json:"subsidy_type,omitempty"`
	Type *int `json:"type,omitempty"`
	ZsDuoId *int64 `json:"zs_duo_id,omitempty"`
}

type PddDdkOrderListIncrementGetResponseOrderListGetResponseOrderListItemSubsidyListItem struct {
	SubsidyAmount *int64 `json:"subsidy_amount,omitempty"`
	SubsidyOrderRemark *string `json:"subsidy_order_remark,omitempty"`
	SubsidyType *int `json:"subsidy_type,omitempty"`
}
