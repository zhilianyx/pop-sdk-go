package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderSpecificOrderInformationGetResponse struct {
	pop.PopBaseResponse
	SpecificOrderInfo *PddOrderSpecificOrderInformationGetResponseSpecificOrderInfo `json:"specific_order_info,omitempty"`
}

type PddOrderSpecificOrderInformationGetResponseSpecificOrderInfo struct {
	AfterSalesStatus *int `json:"after_sales_status,omitempty"`
	BuyerMemo *string `json:"buyer_memo,omitempty"`
	CreatedTime *string `json:"created_time,omitempty"`
	DeliveryScheduleSubOrderList []PddOrderSpecificOrderInformationGetResponseSpecificOrderInfoDeliveryScheduleSubOrderListItem `json:"delivery_schedule_sub_order_list,omitempty"`
	ExpressMemos []PddOrderSpecificOrderInformationGetResponseSpecificOrderInfoExpressMemosItem `json:"express_memos,omitempty"`
	ItemList []PddOrderSpecificOrderInformationGetResponseSpecificOrderInfoItemListItem `json:"item_list,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	OrderStatus *int `json:"order_status,omitempty"`
	RefundStatus *int `json:"refund_status,omitempty"`
	Remark *string `json:"remark,omitempty"`
	RemarkTag *int `json:"remark_tag,omitempty"`
	RemarkTagName *string `json:"remark_tag_name,omitempty"`
	RiskControlStatus *int `json:"risk_control_status,omitempty"`
}

type PddOrderSpecificOrderInformationGetResponseSpecificOrderInfoDeliveryScheduleSubOrderListItem struct {
	City *string `json:"city,omitempty"`
	CityId *int `json:"city_id,omitempty"`
	GoodsEntryList []PddOrderSpecificOrderInformationGetResponseSpecificOrderInfoDeliveryScheduleSubOrderListItemGoodsEntryListItem `json:"goods_entry_list,omitempty"`
	LastShipTime *string `json:"last_ship_time,omitempty"`
	LogisticsId *int `json:"logistics_id,omitempty"`
	Province *string `json:"province,omitempty"`
	ProvinceId *int `json:"province_id,omitempty"`
	ReceiverAddress *string `json:"receiver_address,omitempty"`
	ReceiverName *string `json:"receiver_name,omitempty"`
	ReceiverPhone *string `json:"receiver_phone,omitempty"`
	SequenceId *int `json:"sequence_id,omitempty"`
	SubOrderStatus *int `json:"sub_order_status,omitempty"`
	Town *string `json:"town,omitempty"`
	TownId *int `json:"town_id,omitempty"`
	TrackingNumber *string `json:"tracking_number,omitempty"`
	Street *string `json:"street,omitempty"`
}

type PddOrderSpecificOrderInformationGetResponseSpecificOrderInfoDeliveryScheduleSubOrderListItemGoodsEntryListItem struct {
	Name *string `json:"name,omitempty"`
}

type PddOrderSpecificOrderInformationGetResponseSpecificOrderInfoExpressMemosItem struct {
	Scene *int `json:"scene,omitempty"`
	Tag *string `json:"tag,omitempty"`
}

type PddOrderSpecificOrderInformationGetResponseSpecificOrderInfoItemListItem struct {
	GoodsCount *int `json:"goods_count,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsImg *string `json:"goods_img,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsPrice *float64 `json:"goods_price,omitempty"`
	GoodsSpec *string `json:"goods_spec,omitempty"`
	OuterGoodsId *string `json:"outer_goods_id,omitempty"`
	OuterId *string `json:"outer_id,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
}
