package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttHelpSellQueryCommissionResponse struct {
	pop.PopBaseResponse
	Response *PddKttHelpSellQueryCommissionResponseResponse `json:"response,omitempty"`
}

type PddKttHelpSellQueryCommissionResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKttHelpSellQueryCommissionResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKttHelpSellQueryCommissionResponseResponseResult struct {
	ParentOrderCommissionList []PddKttHelpSellQueryCommissionResponseResponseResultParentOrderCommissionListItem `json:"parent_order_commission_list,omitempty"`
}

type PddKttHelpSellQueryCommissionResponseResponseResultParentOrderCommissionListItem struct {
	OrderCommissionList []PddKttHelpSellQueryCommissionResponseResponseResultParentOrderCommissionListItemOrderCommissionListItem `json:"order_commission_list,omitempty"`
	ParentOrderSn *string `json:"parent_order_sn,omitempty"`
}

type PddKttHelpSellQueryCommissionResponseResponseResultParentOrderCommissionListItemOrderCommissionListItem struct {
	GoodsCommission *int64 `json:"goods_commission,omitempty"`
	GoodsCommissionStatus *int `json:"goods_commission_status,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
}
