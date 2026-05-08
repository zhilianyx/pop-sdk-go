package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttPurchaseOrderDeliveryResponse struct {
	pop.PopBaseResponse
	PddKttPurchaseOrderDeliveryResponse *PddKttPurchaseOrderDeliveryResponseInnerPddKttPurchaseOrderDeliveryResponse `json:"pdd_ktt_purchase_order_delivery_response,omitempty"`
}

type PddKttPurchaseOrderDeliveryResponseInnerPddKttPurchaseOrderDeliveryResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKttPurchaseOrderDeliveryResponseInnerPddKttPurchaseOrderDeliveryResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKttPurchaseOrderDeliveryResponseInnerPddKttPurchaseOrderDeliveryResponseResult struct {
	IsAllSuccess *bool `json:"is_all_success,omitempty"`
}
