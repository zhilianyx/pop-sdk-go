package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPromotionMerchantCouponListGetResponse struct {
	pop.PopBaseResponse
	MerchantCouponBatchListResponse *PddPromotionMerchantCouponListGetResponseMerchantCouponBatchListResponse `json:"merchant_coupon_batch_list_response,omitempty"`
}

type PddPromotionMerchantCouponListGetResponseMerchantCouponBatchListResponse struct {
	TotalSize *int `json:"total_size,omitempty"`
	CouponBatchList []PddPromotionMerchantCouponListGetResponseMerchantCouponBatchListResponseCouponBatchListItem `json:"coupon_batch_list,omitempty"`
}

type PddPromotionMerchantCouponListGetResponseMerchantCouponBatchListResponseCouponBatchListItem struct {
	Id *int64 `json:"id,omitempty"`
	BatchName *string `json:"batch_name,omitempty"`
	BatchDesc *string `json:"batch_desc,omitempty"`
	DiscountType *int `json:"discount_type,omitempty"`
	DiscountParam *int64 `json:"discount_param,omitempty"`
	InitQuantity *int64 `json:"init_quantity,omitempty"`
	RemainQuantity *int64 `json:"remain_quantity,omitempty"`
	UsedQuantity *int64 `json:"used_quantity,omitempty"`
	UserLimit *int64 `json:"user_limit,omitempty"`
	MaxDiscountAmount *int64 `json:"max_discount_amount,omitempty"`
	Duration *int64 `json:"duration,omitempty"`
	PeriodType *int `json:"period_type,omitempty"`
	BatchStartTime *int64 `json:"batch_start_time,omitempty"`
	BatchEndTime *int64 `json:"batch_end_time,omitempty"`
	SourceType *int `json:"source_type,omitempty"`
	Type *int `json:"type,omitempty"`
	Status *int `json:"status,omitempty"`
	Rules *string `json:"rules,omitempty"`
	DisplayType *int `json:"display_type,omitempty"`
	CreatedAt *int64 `json:"created_at,omitempty"`
}
