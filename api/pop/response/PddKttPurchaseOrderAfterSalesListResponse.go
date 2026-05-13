package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttPurchaseOrderAfterSalesListResponse struct {
	pop.PopBaseResponse
	KttPurchaseOrderAfterSalesListResponse *PddKttPurchaseOrderAfterSalesListResponseKttPurchaseOrderAfterSalesListResponse `json:"ktt_purchase_order_after_sales_list_response,omitempty"`
}

type PddKttPurchaseOrderAfterSalesListResponseKttPurchaseOrderAfterSalesListResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKttPurchaseOrderAfterSalesListResponseKttPurchaseOrderAfterSalesListResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKttPurchaseOrderAfterSalesListResponseKttPurchaseOrderAfterSalesListResponseResult struct {
	AfterSalesList []PddKttPurchaseOrderAfterSalesListResponseKttPurchaseOrderAfterSalesListResponseResultAfterSalesListItem `json:"after_sales_list,omitempty"`
	TotalCount *int `json:"total_count,omitempty"`
}

type PddKttPurchaseOrderAfterSalesListResponseKttPurchaseOrderAfterSalesListResponseResultAfterSalesListItem struct {
	AfterSalesBizSn *string `json:"after_sales_biz_sn,omitempty"`
	AfterSalesStatus *int `json:"after_sales_status,omitempty"`
	ApplyType *int `json:"apply_type,omitempty"`
	CreatedAt *int64 `json:"created_at,omitempty"`
	ImageList []*string `json:"image_list,omitempty"`
	LogisticsList []PddKttPurchaseOrderAfterSalesListResponseKttPurchaseOrderAfterSalesListResponseResultAfterSalesListItemLogisticsListItem `json:"logistics_list,omitempty"`
	ParentOrderSn *string `json:"parent_order_sn,omitempty"`
	Reason *string `json:"reason,omitempty"`
	RefundAmount *int64 `json:"refund_amount,omitempty"`
	RefundGoodsAmount *int64 `json:"refund_goods_amount,omitempty"`
	RefundShippingAmount *int64 `json:"refund_shipping_amount,omitempty"`
	SubItemList []PddKttPurchaseOrderAfterSalesListResponseKttPurchaseOrderAfterSalesListResponseResultAfterSalesListItemSubItemListItem `json:"sub_item_list,omitempty"`
	SupplierDescription *string `json:"supplier_description,omitempty"`
	SupplyDescription *string `json:"supply_description,omitempty"`
	UpdatedAt *int64 `json:"updated_at,omitempty"`
}

type PddKttPurchaseOrderAfterSalesListResponseKttPurchaseOrderAfterSalesListResponseResultAfterSalesListItemLogisticsListItem struct {
	ShipName *string `json:"ship_name,omitempty"`
	TrackNo *string `json:"track_no,omitempty"`
}

type PddKttPurchaseOrderAfterSalesListResponseKttPurchaseOrderAfterSalesListResponseResultAfterSalesListItemSubItemListItem struct {
	CancelNumber *int `json:"cancel_number,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	RefundGoodsAmount *int64 `json:"refund_goods_amount,omitempty"`
}
