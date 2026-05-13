package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkOauthOrderListIncrementGetResponse struct {
	pop.PopBaseResponse
	OrderListGetResponse *PddDdkOauthOrderListIncrementGetResponseOrderListGetResponse `json:"order_list_get_response,omitempty"`
}

type PddDdkOauthOrderListIncrementGetResponseOrderListGetResponse struct {
	OrderList []PddDdkOauthOrderListIncrementGetResponseOrderListGetResponseOrderListItem `json:"order_list,omitempty"`
	TotalCount *int64 `json:"total_count,omitempty"`
}

type PddDdkOauthOrderListIncrementGetResponseOrderListGetResponseOrderListItem struct {
	AuthDuoIdServiceFee *int64 `json:"auth_duo_id_service_fee,omitempty"`
	CpaNew *int `json:"cpa_new,omitempty"`
	CpsLevel *int `json:"cps_level,omitempty"`
	DuoIdServiceFee *int64 `json:"duo_id_service_fee,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsPrice *int64 `json:"goods_price,omitempty"`
	GoodsQuantity *int64 `json:"goods_quantity,omitempty"`
	GoodsSign *string `json:"goods_sign,omitempty"`
	GoodsThumbnailUrl *string `json:"goods_thumbnail_url,omitempty"`
	OrderAmount *int64 `json:"order_amount,omitempty"`
	OrderCreateTime *int64 `json:"order_create_time,omitempty"`
	OrderGroupSuccessTime *int64 `json:"order_group_success_time,omitempty"`
	OrderModifyAt *int64 `json:"order_modify_at,omitempty"`
	OrderPayTime *int64 `json:"order_pay_time,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	OrderStatus *int `json:"order_status,omitempty"`
	OrderStatusDesc *string `json:"order_status_desc,omitempty"`
	OrderVerifyTime *int64 `json:"order_verify_time,omitempty"`
	PId *string `json:"p_id,omitempty"`
	PromotionAmount *int64 `json:"promotion_amount,omitempty"`
	PromotionRate *int64 `json:"promotion_rate,omitempty"`
	SceneAtMarketFee *int64 `json:"scene_at_market_fee,omitempty"`
	SubsidyDuoAmountLevel *int64 `json:"subsidy_duo_amount_level,omitempty"`
	SubsidyList []PddDdkOauthOrderListIncrementGetResponseOrderListGetResponseOrderListItemSubsidyListItem `json:"subsidy_list,omitempty"`
}

type PddDdkOauthOrderListIncrementGetResponseOrderListGetResponseOrderListItemSubsidyListItem struct {
	SubsidyAmount *int64 `json:"subsidy_amount,omitempty"`
	SubsidyType *int `json:"subsidy_type,omitempty"`
	SubsidyOrderRemark *string `json:"subsidy_order_remark,omitempty"`
}
