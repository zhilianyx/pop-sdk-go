package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttPurchaseOrderLogisticReplaceResponse struct {
	pop.PopBaseResponse
	KttPurchaseOrderLogisticsReplaceResponse *PddKttPurchaseOrderLogisticReplaceResponseKttPurchaseOrderLogisticsReplaceResponse `json:"ktt_purchase_order_logistics_replace_response,omitempty"`
}

type PddKttPurchaseOrderLogisticReplaceResponseKttPurchaseOrderLogisticsReplaceResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKttPurchaseOrderLogisticReplaceResponseKttPurchaseOrderLogisticsReplaceResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKttPurchaseOrderLogisticReplaceResponseKttPurchaseOrderLogisticsReplaceResponseResult struct {
	IsAllSuccess *bool `json:"is_all_success,omitempty"`
}
