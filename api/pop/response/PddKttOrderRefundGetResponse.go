package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttOrderRefundGetResponse struct {
	pop.PopBaseResponse
	KttRefundGetResponse *PddKttOrderRefundGetResponseKttRefundGetResponse `json:"ktt_refund_get_response,omitempty"`
}

type PddKttOrderRefundGetResponseKttRefundGetResponse struct {
	HasNext *bool `json:"has_next,omitempty"`
	List []PddKttOrderRefundGetResponseKttRefundGetResponseListItem `json:"list,omitempty"`
}

type PddKttOrderRefundGetResponseKttRefundGetResponseListItem struct {
	AfterSalesBizSn *string `json:"after_sales_biz_sn,omitempty"`
	AfterSalesStatus *int `json:"after_sales_status,omitempty"`
	ApplyExtension *PddKttOrderRefundGetResponseKttRefundGetResponseListItemApplyExtension `json:"apply_extension,omitempty"`
	ApplyType *int `json:"apply_type,omitempty"`
	CreatedAt *string `json:"created_at,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	ReturnGoodsExtension *PddKttOrderRefundGetResponseKttRefundGetResponseListItemReturnGoodsExtension `json:"return_goods_extension,omitempty"`
	UpdatedAt *string `json:"updated_at,omitempty"`
}

type PddKttOrderRefundGetResponseKttRefundGetResponseListItemApplyExtension struct {
	Description *string `json:"description,omitempty"`
	ImageList []*string `json:"image_list,omitempty"`
	Reason *string `json:"reason,omitempty"`
	RefundAmount *int `json:"refund_amount,omitempty"`
	RefundShippingAmount *int `json:"refund_shipping_amount,omitempty"`
	SubExtensions []PddKttOrderRefundGetResponseKttRefundGetResponseListItemApplyExtensionSubExtensionsItem `json:"sub_extensions,omitempty"`
}

type PddKttOrderRefundGetResponseKttRefundGetResponseListItemApplyExtensionSubExtensionsItem struct {
	RefundAmount *int `json:"refund_amount,omitempty"`
	SubOrderSn *string `json:"sub_order_sn,omitempty"`
}

type PddKttOrderRefundGetResponseKttRefundGetResponseListItemReturnGoodsExtension struct {
	LogisticsList []PddKttOrderRefundGetResponseKttRefundGetResponseListItemReturnGoodsExtensionLogisticsListItem `json:"logistics_list,omitempty"`
}

type PddKttOrderRefundGetResponseKttRefundGetResponseListItemReturnGoodsExtensionLogisticsListItem struct {
	Company *string `json:"company,omitempty"`
	TrackNo *string `json:"track_no,omitempty"`
}
