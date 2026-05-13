package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddCloudWmsOrderSendRequest struct {
	pop.BaseRequest
	WmsOrderSendRequest *PddCloudWmsOrderSendRequestWmsOrderSendRequest `json:"wms_order_send_request,omitempty"`
}

func (r *PddCloudWmsOrderSendRequest) GetType() string { return "pdd.cloud.wms.order.send" }

func (r *PddCloudWmsOrderSendRequest) GetPlatform() int { return 1 }

func (r *PddCloudWmsOrderSendRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "wms_order_send_request", r.WmsOrderSendRequest)
	return m
}

type PddCloudWmsOrderSendRequestWmsOrderSendRequest struct {
	OwnerCode *string `json:"owner_code,omitempty"`
	OwnerName *string `json:"owner_name,omitempty"`
	WarehouseCode *string `json:"warehouse_code,omitempty"`
	WarehouseType *string `json:"warehouse_type,omitempty"`
	OrderType *string `json:"order_type,omitempty"`
	DeliveryOrderCode *string `json:"delivery_order_code,omitempty"`
	SourceOrderCode *string `json:"source_order_code,omitempty"`
	SourcePlatformCode *string `json:"source_platform_code,omitempty"`
	ShopNick *string `json:"shop_nick,omitempty"`
	SellerNick *string `json:"seller_nick,omitempty"`
	BuyerNick *string `json:"buyer_nick,omitempty"`
	CreateTime *string `json:"create_time,omitempty"`
	OrderTime *string `json:"order_time,omitempty"`
	PayTime *string `json:"pay_time,omitempty"`
	OperateTime *string `json:"operate_time,omitempty"`
	OrderFlag *string `json:"order_flag,omitempty"`
	TotalAmount *int `json:"total_amount,omitempty"`
	DiscountAmount *int `json:"discount_amount,omitempty"`
	Freight *int `json:"freight,omitempty"`
	ActualAmount *int `json:"actual_amount,omitempty"`
	LogisticsCode *string `json:"logistics_code,omitempty"`
	LogisticsNo *string `json:"logistics_no,omitempty"`
	SellerMessage *string `json:"seller_message,omitempty"`
	BuyerMessage *string `json:"buyer_message,omitempty"`
	InvoiceFlag *bool `json:"invoice_flag,omitempty"`
	InvoiceInfo *PddCloudWmsOrderSendRequestWmsOrderSendRequestInvoiceInfo `json:"invoice_info,omitempty"`
	Remark *string `json:"remark,omitempty"`
	NoStackTag *string `json:"no_stack_tag,omitempty"`
	SenderInfo *PddCloudWmsOrderSendRequestWmsOrderSendRequestSenderInfo `json:"senderInfo,omitempty"`
	ReceiverInfo *PddCloudWmsOrderSendRequestWmsOrderSendRequestReceiverInfo `json:"receiverInfo,omitempty"`
	OrderLineList []PddCloudWmsOrderSendRequestWmsOrderSendRequestOrderLineListItem `json:"order_line_list,omitempty"`
	ExtendProps *string `json:"extendProps,omitempty"`
	Token *string `json:"token,omitempty"`
	CustomerId *string `json:"customerId,omitempty"`
}

type PddCloudWmsOrderSendRequestWmsOrderSendRequestInvoiceInfo struct {
	InvoiceType *string `json:"invoice_type,omitempty"`
	InvoiceHead *string `json:"invoice_head,omitempty"`
	InvoiceContent *string `json:"invoice_content,omitempty"`
	InvoiceTaxNumber *string `json:"invoice_tax_number,omitempty"`
	InvoiceExtFields *string `json:"invoice_ext_fields,omitempty"`
}

type PddCloudWmsOrderSendRequestWmsOrderSendRequestSenderInfo struct {
	Address *PddCloudWmsOrderSendRequestWmsOrderSendRequestSenderInfoAddress `json:"address,omitempty"`
	Mobile *string `json:"mobile,omitempty"`
	Name *string `json:"name,omitempty"`
	Phone *string `json:"phone,omitempty"`
	Zipcode *string `json:"zipcode,omitempty"`
}

type PddCloudWmsOrderSendRequestWmsOrderSendRequestSenderInfoAddress struct {
	City *string `json:"city,omitempty"`
	Detail *string `json:"detail,omitempty"`
	District *string `json:"district,omitempty"`
	Province *string `json:"province,omitempty"`
	Town *string `json:"town,omitempty"`
	Country *string `json:"country,omitempty"`
}

type PddCloudWmsOrderSendRequestWmsOrderSendRequestReceiverInfo struct {
	Address *PddCloudWmsOrderSendRequestWmsOrderSendRequestReceiverInfoAddress `json:"address,omitempty"`
	Mobile *string `json:"mobile,omitempty"`
	Name *string `json:"name,omitempty"`
	Phone *string `json:"phone,omitempty"`
	Zipcode *string `json:"zipcode,omitempty"`
}

type PddCloudWmsOrderSendRequestWmsOrderSendRequestReceiverInfoAddress struct {
	City *string `json:"city,omitempty"`
	Detail *string `json:"detail,omitempty"`
	District *string `json:"district,omitempty"`
	Province *string `json:"province,omitempty"`
	Town *string `json:"town,omitempty"`
	Country *string `json:"country,omitempty"`
}

type PddCloudWmsOrderSendRequestWmsOrderSendRequestOrderLineListItem struct {
	OrderLineNo *string `json:"order_line_no,omitempty"`
	SourceOrderCode *string `json:"source_order_code,omitempty"`
	SubSourceOrderCode *string `json:"sub_source_order_code,omitempty"`
	OwnerCode *string `json:"owner_code,omitempty"`
	ItemId *string `json:"item_id,omitempty"`
	ItemCode *string `json:"item_code,omitempty"`
	ItemName *string `json:"item_name,omitempty"`
	ItemQuantity *int `json:"item_quantity,omitempty"`
	RetailPrice *string `json:"retail_price,omitempty"`
	ActualPrice *string `json:"actual_price,omitempty"`
	DiscountAmount *string `json:"discount_amount,omitempty"`
	BatchCode *string `json:"batch_code,omitempty"`
	Remark *string `json:"remark,omitempty"`
	OrderExtFields *string `json:"order_ext_fields,omitempty"`
}
