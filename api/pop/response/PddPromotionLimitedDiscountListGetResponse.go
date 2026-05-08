package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPromotionLimitedDiscountListGetResponse struct {
	pop.PopBaseResponse
	OnlineSum *int64 `json:"online_sum,omitempty"`
	OpenGoodsActivityList []PddPromotionLimitedDiscountListGetResponseOpenGoodsActivityListItem `json:"open_goods_activity_list,omitempty"`
	Order *int `json:"order,omitempty"`
	PageNo *int64 `json:"page_no,omitempty"`
	PageSize *int64 `json:"page_size,omitempty"`
	RecordSum *int64 `json:"record_sum,omitempty"`
}

type PddPromotionLimitedDiscountListGetResponseOpenGoodsActivityListItem struct {
	ActivityId *int64 `json:"activity_id,omitempty"`
	ActivityName *string `json:"activity_name,omitempty"`
	ActivityType *int `json:"activity_type,omitempty"`
	EndOperationSource *int `json:"end_operation_source,omitempty"`
	EndTime *int64 `json:"end_time,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	OnlineQuantity *int64 `json:"online_quantity,omitempty"`
	PriceInfo []PddPromotionLimitedDiscountListGetResponseOpenGoodsActivityListItemPriceInfoItem `json:"price_info,omitempty"`
	StartTime *int64 `json:"start_time,omitempty"`
	Status *int `json:"status,omitempty"`
}

type PddPromotionLimitedDiscountListGetResponseOpenGoodsActivityListItemPriceInfoItem struct {
	ActivityQuantity *int64 `json:"activity_quantity,omitempty"`
	ActivityStockQuantity *int64 `json:"activity_stock_quantity,omitempty"`
	DetailId *int64 `json:"detail_id,omitempty"`
	Discount *int64 `json:"discount,omitempty"`
	DiscountRange *string `json:"discount_range,omitempty"`
	MaxPreSalePrice *int64 `json:"max_pre_sale_price,omitempty"`
	MinPreSalePrice *int64 `json:"min_pre_sale_price,omitempty"`
	OpenSkuPrices []PddPromotionLimitedDiscountListGetResponseOpenGoodsActivityListItemPriceInfoItemOpenSkuPricesItem `json:"open_sku_prices,omitempty"`
	UserActivityLimit *int64 `json:"user_activity_limit,omitempty"`
}

type PddPromotionLimitedDiscountListGetResponseOpenGoodsActivityListItemPriceInfoItemOpenSkuPricesItem struct {
	ActivityPrice *int64 `json:"activity_price,omitempty"`
	Discount *string `json:"discount,omitempty"`
	GroupPrice *int64 `json:"group_price,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	SkuName *string `json:"sku_name,omitempty"`
}
