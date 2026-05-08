package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttAfterSalesIncrementListResponse struct {
	pop.PopBaseResponse
	KttAfterSalesIncermetListResponse *PddKttAfterSalesIncrementListResponseKttAfterSalesIncermetListResponse `json:"ktt_after_sales_incermet_list_response,omitempty"`
}

type PddKttAfterSalesIncrementListResponseKttAfterSalesIncermetListResponse struct {
	HasNext *bool `json:"has_next,omitempty"`
	List []PddKttAfterSalesIncrementListResponseKttAfterSalesIncermetListResponseListItem `json:"list,omitempty"`
}

type PddKttAfterSalesIncrementListResponseKttAfterSalesIncermetListResponseListItem struct {
	AfterSalesBizSn *string `json:"after_sales_biz_sn,omitempty"`
	AfterSalesStatus *int `json:"after_sales_status,omitempty"`
	ApplyExtension *PddKttAfterSalesIncrementListResponseKttAfterSalesIncermetListResponseListItemApplyExtension `json:"apply_extension,omitempty"`
	ApplyType *int `json:"apply_type,omitempty"`
	CreatedAt *string `json:"created_at,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	ReturnGoodsExtension *PddKttAfterSalesIncrementListResponseKttAfterSalesIncermetListResponseListItemReturnGoodsExtension `json:"return_goods_extension,omitempty"`
	UpdatedAt *string `json:"updated_at,omitempty"`
}

type PddKttAfterSalesIncrementListResponseKttAfterSalesIncermetListResponseListItemApplyExtension struct {
	Description *string `json:"description,omitempty"`
	ImageList []*string `json:"image_list,omitempty"`
	Reason *string `json:"reason,omitempty"`
	RefundAmount *int `json:"refund_amount,omitempty"`
	RefundShippingAmount *int `json:"refund_shipping_amount,omitempty"`
	SubExtensions []PddKttAfterSalesIncrementListResponseKttAfterSalesIncermetListResponseListItemApplyExtensionSubExtensionsItem `json:"sub_extensions,omitempty"`
}

type PddKttAfterSalesIncrementListResponseKttAfterSalesIncermetListResponseListItemApplyExtensionSubExtensionsItem struct {
	RefundAmount *int `json:"refund_amount,omitempty"`
	SubOrderSn *string `json:"sub_order_sn,omitempty"`
}

type PddKttAfterSalesIncrementListResponseKttAfterSalesIncermetListResponseListItemReturnGoodsExtension struct {
	LogisticsList []PddKttAfterSalesIncrementListResponseKttAfterSalesIncermetListResponseListItemReturnGoodsExtensionLogisticsListItem `json:"logistics_list,omitempty"`
}

type PddKttAfterSalesIncrementListResponseKttAfterSalesIncermetListResponseListItemReturnGoodsExtensionLogisticsListItem struct {
	Company *string `json:"company,omitempty"`
	TrackNo *string `json:"track_no,omitempty"`
}
