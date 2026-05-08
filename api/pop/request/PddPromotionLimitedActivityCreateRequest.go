package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPromotionLimitedActivityCreateRequest struct {
	pop.BaseRequest
	Request []PddPromotionLimitedActivityCreateRequestRequestItem `json:"request,omitempty"`
}

func (r *PddPromotionLimitedActivityCreateRequest) GetType() string { return "pdd.promotion.limited.activity.create" }

func (r *PddPromotionLimitedActivityCreateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddPromotionLimitedActivityCreateRequestRequestItem struct {
	ActivityName *string `json:"activity_name,omitempty"`
	ActivityType *int `json:"activity_type,omitempty"`
	Discount *int64 `json:"discount,omitempty"`
	EndTime *int64 `json:"end_time,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	Quantity *int64 `json:"quantity,omitempty"`
	SkuPriceList []PddPromotionLimitedActivityCreateRequestRequestItemSkuPriceListItem `json:"sku_price_list,omitempty"`
	StartTime *int64 `json:"start_time,omitempty"`
	UserActivityLimit *int64 `json:"user_activity_limit,omitempty"`
}

type PddPromotionLimitedActivityCreateRequestRequestItemSkuPriceListItem struct {
	ActivityPrice *int64 `json:"activity_price,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
}
