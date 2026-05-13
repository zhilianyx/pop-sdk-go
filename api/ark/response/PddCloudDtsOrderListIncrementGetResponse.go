package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddCloudDtsOrderListIncrementGetResponse struct {
	pop.PopBaseResponse
	OrderSnIncrementGetResponse *PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponse `json:"order_sn_increment_get_response,omitempty"`
}

type PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	HasNext *bool `json:"has_next,omitempty"`
	IsSuccess *bool `json:"is_success,omitempty"`
	OrderSnList []PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItem `json:"order_sn_list,omitempty"`
	SubCode *int `json:"sub_code,omitempty"`
	SubMsg *string `json:"sub_msg,omitempty"`
	TotalCount *int `json:"total_count,omitempty"`
}

type PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItem struct {
	Address *string `json:"address,omitempty"`
	AddressMask *string `json:"address_mask,omitempty"`
	AfterSalesStatus *int `json:"after_sales_status,omitempty"`
	BondedWarehouse *string `json:"bonded_warehouse,omitempty"`
	BoughtFromVegetableInfo *PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemBoughtFromVegetableInfo `json:"bought_from_vegetable_info,omitempty"`
	BuyerMemo *string `json:"buyer_memo,omitempty"`
	CapitalFreeDiscount *float64 `json:"capital_free_discount,omitempty"`
	CardInfoList []PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemCardInfoListItem `json:"card_info_list,omitempty"`
	CatId1 *int64 `json:"cat_id_1,omitempty"`
	CatId2 *int64 `json:"cat_id_2,omitempty"`
	CatId3 *int64 `json:"cat_id_3,omitempty"`
	CatId4 *int64 `json:"cat_id_4,omitempty"`
	City *string `json:"city,omitempty"`
	CityId *int `json:"city_id,omitempty"`
	ConfirmStatus *int `json:"confirm_status,omitempty"`
	ConfirmTime *string `json:"confirm_time,omitempty"`
	ConsolidateInfo *PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemConsolidateInfo `json:"consolidate_info,omitempty"`
	ContactMobile *string `json:"contact_mobile,omitempty"`
	Country *string `json:"country,omitempty"`
	CountryId *int `json:"country_id,omitempty"`
	CreatedTime *string `json:"created_time,omitempty"`
	DeliveryHomeValue *float64 `json:"delivery_home_value,omitempty"`
	DeliveryInstallValue *float64 `json:"delivery_install_value,omitempty"`
	DiscountAmount *float64 `json:"discount_amount,omitempty"`
	DuoDuoPayReduction *float64 `json:"duo_duo_pay_reduction,omitempty"`
	DuoduoWholesale *int `json:"duoduo_wholesale,omitempty"`
	ExtFields *string `json:"ext_fields,omitempty"`
	ExtendedWarrantyInfo *PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemExtendedWarrantyInfo `json:"extended_warranty_info,omitempty"`
	ExtraDeliveryList []PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemExtraDeliveryListItem `json:"extra_delivery_list,omitempty"`
	FreeSf *int `json:"free_sf,omitempty"`
	GiftDeliveryList []PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemGiftDeliveryListItem `json:"gift_delivery_list,omitempty"`
	GiftList []PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemGiftListItem `json:"gift_list,omitempty"`
	GiftOrderStatus *int `json:"gift_order_status,omitempty"`
	GoodsAmount *float64 `json:"goods_amount,omitempty"`
	GovernmentSubsidySettleDetails []PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemGovernmentSubsidySettleDetailsItem `json:"government_subsidy_settle_details,omitempty"`
	GroupOrderId *int64 `json:"group_order_id,omitempty"`
	GroupRole *int `json:"group_role,omitempty"`
	GroupStatus *int `json:"group_status,omitempty"`
	HomeDeliveryType *int `json:"home_delivery_type,omitempty"`
	HomeInstallValue *float64 `json:"home_install_value,omitempty"`
	IdentificationStatus *int `json:"identification_status,omitempty"`
	InnerTransactionId *string `json:"inner_transaction_id,omitempty"`
	InvoiceStatus *int `json:"invoice_status,omitempty"`
	IsLuckyFlag *int `json:"is_lucky_flag,omitempty"`
	IsPreSale *int `json:"is_pre_sale,omitempty"`
	IsStockOut *int `json:"is_stock_out,omitempty"`
	ItemList []PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemItemListItem `json:"item_list,omitempty"`
	LastShipTime *string `json:"last_ship_time,omitempty"`
	LogisticsId *int64 `json:"logistics_id,omitempty"`
	MktBizType *int `json:"mkt_biz_type,omitempty"`
	OnlySupportReplace *int `json:"only_support_replace,omitempty"`
	OpenAddressId *string `json:"open_address_id,omitempty"`
	OpenAddressId2 *string `json:"open_address_id_2,omitempty"`
	OrderChangeAmount *float64 `json:"order_change_amount,omitempty"`
	OrderDepotInfo *PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemOrderDepotInfo `json:"order_depot_info,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	OrderStatus *int `json:"order_status,omitempty"`
	OrderTagList []PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemOrderTagListItem `json:"order_tag_list,omitempty"`
	PayAmount *float64 `json:"pay_amount,omitempty"`
	PayNo *string `json:"pay_no,omitempty"`
	PayTime *string `json:"pay_time,omitempty"`
	PayType *string `json:"pay_type,omitempty"`
	PdpModified *string `json:"pdp_modified,omitempty"`
	PlatformDiscount *float64 `json:"platform_discount,omitempty"`
	Postage *float64 `json:"postage,omitempty"`
	PreSaleTime *string `json:"pre_sale_time,omitempty"`
	PromiseDeliveryTime *string `json:"promise_delivery_time,omitempty"`
	PromotionDetailList []PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemPromotionDetailListItem `json:"promotion_detail_list,omitempty"`
	Province *string `json:"province,omitempty"`
	ProvinceId *int `json:"province_id,omitempty"`
	ReceiveTime *string `json:"receive_time,omitempty"`
	ReceiverAddress *string `json:"receiver_address,omitempty"`
	ReceiverAddressMask *string `json:"receiver_address_mask,omitempty"`
	ReceiverName *string `json:"receiver_name,omitempty"`
	ReceiverNameMask *string `json:"receiver_name_mask,omitempty"`
	ReceiverPhone *string `json:"receiver_phone,omitempty"`
	ReceiverPhoneMask *string `json:"receiver_phone_mask,omitempty"`
	RefundStatus *int `json:"refund_status,omitempty"`
	RelatedOrderList []PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemRelatedOrderListItem `json:"related_order_list,omitempty"`
	Remark *string `json:"remark,omitempty"`
	RemarkTag *string `json:"remark_tag,omitempty"`
	RemarkTagName *string `json:"remark_tag_name,omitempty"`
	ResendDeliveryList []PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemResendDeliveryListItem `json:"resend_delivery_list,omitempty"`
	ReturnFreightPayer *int `json:"return_freight_payer,omitempty"`
	RiskControlStatus *int `json:"risk_control_status,omitempty"`
	SelfContained *int `json:"self_contained,omitempty"`
	SellerDiscount *float64 `json:"seller_discount,omitempty"`
	ServiceFeeDetail []PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemServiceFeeDetailItem `json:"service_fee_detail,omitempty"`
	ShipAdditionalLinkOrder *string `json:"ship_additional_link_order,omitempty"`
	ShipAdditionalOriginOrder *string `json:"ship_additional_origin_order,omitempty"`
	ShippingTime *string `json:"shipping_time,omitempty"`
	ShippingType *int `json:"shipping_type,omitempty"`
	StepOrderInfo *PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemStepOrderInfo `json:"step_order_info,omitempty"`
	StockOutHandleStatus *int `json:"stock_out_handle_status,omitempty"`
	SupportNationwideWarranty *int `json:"support_nationwide_warranty,omitempty"`
	Town *string `json:"town,omitempty"`
	TownId *int `json:"town_id,omitempty"`
	TrackingNumber *string `json:"tracking_number,omitempty"`
	TradeInNationalSubsidyAmount *float64 `json:"trade_in_national_subsidy_amount,omitempty"`
	TradeInNationalSubsidyAmountType *int `json:"trade_in_national_subsidy_amount_type,omitempty"`
	TradeType *int `json:"trade_type,omitempty"`
	UpdatedAt *string `json:"updated_at,omitempty"`
	UrgeShippingTime *string `json:"urge_shipping_time,omitempty"`
	YypsDate *string `json:"yyps_date,omitempty"`
	YypsTime *string `json:"yyps_time,omitempty"`
	ExpressMemos []PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemExpressMemosItem `json:"express_memos,omitempty"`
}

type PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemBoughtFromVegetableInfo struct {
	NotSign *int `json:"not_sign,omitempty"`
}

type PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemCardInfoListItem struct {
	CardNo *string `json:"card_no,omitempty"`
	MaskPassword *string `json:"mask_password,omitempty"`
}

type PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemConsolidateInfo struct {
	ConsolidateType *int `json:"consolidate_type,omitempty"`
}

type PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemExtendedWarrantyInfo struct {
	ExtendedWarrantyRange *int `json:"extended_warranty_range,omitempty"`
	ExtendedWarrantyYear *int `json:"extended_warranty_year,omitempty"`
}

type PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemExtraDeliveryListItem struct {
	LogisticsId *int `json:"logistics_id,omitempty"`
	TrackingNumber *string `json:"tracking_number,omitempty"`
}

type PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemGiftDeliveryListItem struct {
	LogisticsId *int `json:"logistics_id,omitempty"`
	TrackingNumber *string `json:"tracking_number,omitempty"`
}

type PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemGiftListItem struct {
	GoodsCount *int `json:"goods_count,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsImg *string `json:"goods_img,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsPrice *float64 `json:"goods_price,omitempty"`
	GoodsSpec *string `json:"goods_spec,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	OuterGoodsId *string `json:"outer_goods_id,omitempty"`
	OuterId *string `json:"outer_id,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
}

type PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemGovernmentSubsidySettleDetailsItem struct {
	Amount *float64 `json:"amount,omitempty"`
	Funder *int `json:"funder,omitempty"`
}

type PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemItemListItem struct {
	GoodsCount *int64 `json:"goods_count,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsImg *string `json:"goods_img,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsPrice *float64 `json:"goods_price,omitempty"`
	GoodsSpec *string `json:"goods_spec,omitempty"`
	OuterGoodsId *string `json:"outer_goods_id,omitempty"`
	OuterId *string `json:"outer_id,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
}

type PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemOrderDepotInfo struct {
	DepotCode *string `json:"depot_code,omitempty"`
	DepotId *string `json:"depot_id,omitempty"`
	DepotName *string `json:"depot_name,omitempty"`
	DepotType *string `json:"depot_type,omitempty"`
	WareId *string `json:"ware_id,omitempty"`
	WareName *string `json:"ware_name,omitempty"`
	WareSn *string `json:"ware_sn,omitempty"`
	WareSubInfoList []PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemOrderDepotInfoWareSubInfoListItem `json:"ware_sub_info_list,omitempty"`
	WareType *int `json:"ware_type,omitempty"`
}

type PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemOrderDepotInfoWareSubInfoListItem struct {
	WareId *int64 `json:"ware_id,omitempty"`
	WareName *string `json:"ware_name,omitempty"`
	WareQuantity *int64 `json:"ware_quantity,omitempty"`
	WareSn *string `json:"ware_sn,omitempty"`
}

type PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemOrderTagListItem struct {
	Name *string `json:"name,omitempty"`
	Value *int `json:"value,omitempty"`
}

type PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemPromotionDetailListItem struct {
	DiscountAmount *float64 `json:"discount_amount,omitempty"`
	PromotionType *int `json:"promotion_type,omitempty"`
}

type PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemRelatedOrderListItem struct {
	OrderSn *string `json:"order_sn,omitempty"`
	RelationType *int `json:"relation_type,omitempty"`
}

type PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemResendDeliveryListItem struct {
	LogisticsId *int `json:"logistics_id,omitempty"`
	TrackingNumber *string `json:"tracking_number,omitempty"`
}

type PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemServiceFeeDetailItem struct {
	ServiceFee *float64 `json:"service_fee,omitempty"`
	ServiceName *string `json:"service_name,omitempty"`
}

type PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemStepOrderInfo struct {
	AdvancedPaidFee *float64 `json:"advanced_paid_fee,omitempty"`
	StepDiscountAmount *float64 `json:"step_discount_amount,omitempty"`
	StepPaidFee *float64 `json:"step_paid_fee,omitempty"`
	StepTradeStatus *int `json:"step_trade_status,omitempty"`
}

type PddCloudDtsOrderListIncrementGetResponseOrderSnIncrementGetResponseOrderSnListItemExpressMemosItem struct {
	Scene *int `json:"scene,omitempty"`
	Tag *string `json:"tag,omitempty"`
}
