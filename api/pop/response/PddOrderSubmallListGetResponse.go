package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderSubmallListGetResponse struct {
	pop.PopBaseResponse
	OrderListGetResponse *PddOrderSubmallListGetResponseOrderListGetResponse `json:"order_list_get_response,omitempty"`
}

type PddOrderSubmallListGetResponseOrderListGetResponse struct {
	HasNext *bool `json:"has_next,omitempty"`
	OrderList []PddOrderSubmallListGetResponseOrderListGetResponseOrderListItem `json:"order_list,omitempty"`
	TotalCount *int `json:"total_count,omitempty"`
}

type PddOrderSubmallListGetResponseOrderListGetResponseOrderListItem struct {
	AfterSalesStatus *int `json:"after_sales_status,omitempty"`
	BrandName *string `json:"brand_name,omitempty"`
	BuyerMemo *string `json:"buyer_memo,omitempty"`
	CatId1 *int64 `json:"cat_id_1,omitempty"`
	CatId2 *int64 `json:"cat_id_2,omitempty"`
	CatId3 *int64 `json:"cat_id_3,omitempty"`
	CatId4 *int64 `json:"cat_id_4,omitempty"`
	City *string `json:"city,omitempty"`
	CityId *int `json:"city_id,omitempty"`
	ConfirmStatus *int `json:"confirm_status,omitempty"`
	ConfirmTime *string `json:"confirm_time,omitempty"`
	Country *string `json:"country,omitempty"`
	CountryId *int `json:"country_id,omitempty"`
	CreatedTime *string `json:"created_time,omitempty"`
	DeliveryHomeValue *float64 `json:"delivery_home_value,omitempty"`
	DeliveryInstallValue *float64 `json:"delivery_install_value,omitempty"`
	DeliveryOneDay *int `json:"delivery_one_day,omitempty"`
	DiscountAmount *float64 `json:"discount_amount,omitempty"`
	DuoDuoPayReduction *float64 `json:"duo_duo_pay_reduction,omitempty"`
	EnergyEfficiencyRate *string `json:"energy_efficiency_rate,omitempty"`
	ExtendedWarrantyInfo *PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemExtendedWarrantyInfo `json:"extended_warranty_info,omitempty"`
	ExtraDeliveryList []PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemExtraDeliveryListItem `json:"extra_delivery_list,omitempty"`
	FreeSf *int `json:"free_sf,omitempty"`
	GiftDeliveryList []PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemGiftDeliveryListItem `json:"gift_delivery_list,omitempty"`
	GiftList []PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemGiftListItem `json:"gift_list,omitempty"`
	GoodsAmount *float64 `json:"goods_amount,omitempty"`
	GovernmentSubsidySettleDetails []PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemGovernmentSubsidySettleDetailsItem `json:"government_subsidy_settle_details,omitempty"`
	HomeDeliveryType *int `json:"home_delivery_type,omitempty"`
	HomeInstallValue *float64 `json:"home_install_value,omitempty"`
	InvoiceStatus *int `json:"invoice_status,omitempty"`
	IsPreSale *int `json:"is_pre_sale,omitempty"`
	IsStockOut *int `json:"is_stock_out,omitempty"`
	ItemList []PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemItemListItem `json:"item_list,omitempty"`
	LastShipTime *string `json:"last_ship_time,omitempty"`
	LogisticsId *int `json:"logistics_id,omitempty"`
	OnlySupportReplace *int `json:"only_support_replace,omitempty"`
	OrderChangeAmount *float64 `json:"order_change_amount,omitempty"`
	OrderDepotInfo *PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemOrderDepotInfo `json:"order_depot_info,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	OrderStatus *int `json:"order_status,omitempty"`
	OrderTagList []PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemOrderTagListItem `json:"order_tag_list,omitempty"`
	PayAmount *float64 `json:"pay_amount,omitempty"`
	PayTime *string `json:"pay_time,omitempty"`
	PlatformDiscount *float64 `json:"platform_discount,omitempty"`
	Postage *float64 `json:"postage,omitempty"`
	PreSaleTime *string `json:"pre_sale_time,omitempty"`
	PromiseDeliveryTime *string `json:"promise_delivery_time,omitempty"`
	PromotionDetailList []PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemPromotionDetailListItem `json:"promotion_detail_list,omitempty"`
	Province *string `json:"province,omitempty"`
	ProvinceId *int `json:"province_id,omitempty"`
	PurchaseMallInfo *PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemPurchaseMallInfo `json:"purchase_mall_info,omitempty"`
	ReceiveTime *string `json:"receive_time,omitempty"`
	ReceiverAddress *string `json:"receiver_address,omitempty"`
	ReceiverName *string `json:"receiver_name,omitempty"`
	ReceiverPhone *string `json:"receiver_phone,omitempty"`
	RefundStatus *int `json:"refund_status,omitempty"`
	Remark *string `json:"remark,omitempty"`
	RemarkTag *int `json:"remark_tag,omitempty"`
	RemarkTagName *string `json:"remark_tag_name,omitempty"`
	ResendDeliveryList []PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemResendDeliveryListItem `json:"resend_delivery_list,omitempty"`
	ReturnFreightPayer *int `json:"return_freight_payer,omitempty"`
	RiskControlStatus *int `json:"risk_control_status,omitempty"`
	SelfContained *int `json:"self_contained,omitempty"`
	SellerDiscount *float64 `json:"seller_discount,omitempty"`
	ServiceFeeDetail []PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemServiceFeeDetailItem `json:"service_fee_detail,omitempty"`
	ShippingTime *string `json:"shipping_time,omitempty"`
	ShippingType *int `json:"shipping_type,omitempty"`
	StockOutHandleStatus *int `json:"stock_out_handle_status,omitempty"`
	SupportNationwideWarranty *int `json:"support_nationwide_warranty,omitempty"`
	Town *string `json:"town,omitempty"`
	TownId *int `json:"town_id,omitempty"`
	TrackingNumber *string `json:"tracking_number,omitempty"`
	TradeInNationalSubsidyAmount *float64 `json:"trade_in_national_subsidy_amount,omitempty"`
	TradeInNationalSubsidyAmountType *int `json:"trade_in_national_subsidy_amount_type,omitempty"`
	UrgeShippingTime *string `json:"urge_shipping_time,omitempty"`
	YypsDate *string `json:"yyps_date,omitempty"`
	YypsTime *string `json:"yyps_time,omitempty"`
	Street *string `json:"street,omitempty"`
}

type PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemExtendedWarrantyInfo struct {
	ExtendedWarrantyRange *int `json:"extended_warranty_range,omitempty"`
	ExtendedWarrantyYear *int `json:"extended_warranty_year,omitempty"`
}

type PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemExtraDeliveryListItem struct {
	LogisticsId *int `json:"logistics_id,omitempty"`
	TrackingNumber *string `json:"tracking_number,omitempty"`
}

type PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemGiftDeliveryListItem struct {
	LogisticsId *int `json:"logistics_id,omitempty"`
	TrackingNumber *string `json:"tracking_number,omitempty"`
}

type PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemGiftListItem struct {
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

type PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemGovernmentSubsidySettleDetailsItem struct {
	Amount *float64 `json:"amount,omitempty"`
	Funder *int `json:"funder,omitempty"`
}

type PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemItemListItem struct {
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

type PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemOrderDepotInfo struct {
	DepotCode *string `json:"depot_code,omitempty"`
	DepotId *int64 `json:"depot_id,omitempty"`
	DepotName *string `json:"depot_name,omitempty"`
	DepotType *string `json:"depot_type,omitempty"`
	WareId *int64 `json:"ware_id,omitempty"`
	WareName *string `json:"ware_name,omitempty"`
	WareSn *string `json:"ware_sn,omitempty"`
	WareSubInfoList []PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemOrderDepotInfoWareSubInfoListItem `json:"ware_sub_info_list,omitempty"`
	WareType *int `json:"ware_type,omitempty"`
}

type PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemOrderDepotInfoWareSubInfoListItem struct {
	WareId *int64 `json:"ware_id,omitempty"`
	WareName *string `json:"ware_name,omitempty"`
	WareQuantity *int64 `json:"ware_quantity,omitempty"`
	WareSn *string `json:"ware_sn,omitempty"`
}

type PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemOrderTagListItem struct {
	Name *string `json:"name,omitempty"`
	Value *int `json:"value,omitempty"`
}

type PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemPromotionDetailListItem struct {
	DiscountAmount *float64 `json:"discount_amount,omitempty"`
	PromotionType *int `json:"promotion_type,omitempty"`
}

type PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemPurchaseMallInfo struct {
	MallId *int64 `json:"mall_id,omitempty"`
	MallName *string `json:"mall_name,omitempty"`
}

type PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemResendDeliveryListItem struct {
	LogisticsId *int `json:"logistics_id,omitempty"`
	TrackingNumber *string `json:"tracking_number,omitempty"`
}

type PddOrderSubmallListGetResponseOrderListGetResponseOrderListItemServiceFeeDetailItem struct {
	ServiceFee *float64 `json:"service_fee,omitempty"`
	ServiceName *string `json:"service_name,omitempty"`
}
