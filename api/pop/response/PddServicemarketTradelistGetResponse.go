package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddServicemarketTradelistGetResponse struct {
	pop.PopBaseResponse
	MallBalanceFlowSearchResponse *PddServicemarketTradelistGetResponseMallBalanceFlowSearchResponse `json:"mall_balance_flow_search_response,omitempty"`
}

type PddServicemarketTradelistGetResponseMallBalanceFlowSearchResponse struct {
	Data []PddServicemarketTradelistGetResponseMallBalanceFlowSearchResponseDataItem `json:"data,omitempty"`
	TotalCount *int `json:"total_count,omitempty"`
}

type PddServicemarketTradelistGetResponseMallBalanceFlowSearchResponseDataItem struct {
	Amount *int64 `json:"amount,omitempty"`
	ClassName *string `json:"class_name,omitempty"`
	CreatedAt *int `json:"created_at,omitempty"`
	GroupType *int `json:"group_type,omitempty"`
	ServiceOrderSn *string `json:"service_order_sn,omitempty"`
	TradeNote *string `json:"trade_note,omitempty"`
}
