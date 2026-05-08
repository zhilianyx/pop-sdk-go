package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddVasOrderSearchResponse struct {
	pop.PopBaseResponse
	VasOrderSearchResponse *PddVasOrderSearchResponseVasOrderSearchResponse `json:"vas_order_search_response,omitempty"`
}

type PddVasOrderSearchResponseVasOrderSearchResponse struct {
	Orders []PddVasOrderSearchResponseVasOrderSearchResponseOrdersItem `json:"orders,omitempty"`
	TotalCount *int `json:"totalCount,omitempty"`
}

type PddVasOrderSearchResponseVasOrderSearchResponseOrdersItem struct {
	Amount *int64 `json:"amount,omitempty"`
	CreateTime *int64 `json:"create_time,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	PayStatus *int `json:"pay_status,omitempty"`
	PayTime *int64 `json:"pay_time,omitempty"`
	ServiceId *int64 `json:"service_id,omitempty"`
	ServiceName *string `json:"service_name,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	SkuSpec *string `json:"sku_spec,omitempty"`
	Source *int `json:"source,omitempty"`
	TimeLength *int64 `json:"time_length,omitempty"`
	RefundFinishTime *int64 `json:"refund_finish_time,omitempty"`
	RefundStatus *int `json:"refund_status,omitempty"`
	MallName *string `json:"mall_name,omitempty"`
}
