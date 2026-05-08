package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPromotionGoodsCouponListGetResponse struct {
	pop.PopBaseResponse
	GoodsCouponBatchListResponse *PddPromotionGoodsCouponListGetResponseGoodsCouponBatchListResponse `json:"goods_coupon_batch_list_response,omitempty"`
}

type PddPromotionGoodsCouponListGetResponseGoodsCouponBatchListResponse struct {
	CouponBatchList []PddPromotionGoodsCouponListGetResponseGoodsCouponBatchListResponseCouponBatchListItem `json:"coupon_batch_list,omitempty"`
	TotalSize *int `json:"total_size,omitempty"`
}

type PddPromotionGoodsCouponListGetResponseGoodsCouponBatchListResponseCouponBatchListItem struct {
	Id *int64 `json:"id,omitempty"`
	BatchDesc *string `json:"batch_desc,omitempty"`
	DiscountParam *int64 `json:"discount_param,omitempty"`
	MinOrderAmount *int64 `json:"min_order_amount,omitempty"`
	InitQuantity *int64 `json:"init_quantity,omitempty"`
	RemainQuantity *int64 `json:"remain_quantity,omitempty"`
	UsedQuantity *int64 `json:"used_quantity,omitempty"`
	UserLimit *int64 `json:"user_limit,omitempty"`
	BatchStartTime *int64 `json:"batch_start_time,omitempty"`
	BatchEndTime *int64 `json:"batch_end_time,omitempty"`
	SourceType *int `json:"source_type,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	ImageUrl *string `json:"image_url,omitempty"`
	Status *int `json:"status,omitempty"`
	CreatedAt *int64 `json:"created_at,omitempty"`
}
