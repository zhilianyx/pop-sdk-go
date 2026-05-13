package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddServicemarketSettlementbillGetResponse struct {
	pop.PopBaseResponse
	SettlementBillSearchResponse *PddServicemarketSettlementbillGetResponseSettlementBillSearchResponse `json:"settlement_bill_search_response,omitempty"`
}

type PddServicemarketSettlementbillGetResponseSettlementBillSearchResponse struct {
	Data []PddServicemarketSettlementbillGetResponseSettlementBillSearchResponseDataItem `json:"data,omitempty"`
	TotalCount *int `json:"total_count,omitempty"`
}

type PddServicemarketSettlementbillGetResponseSettlementBillSearchResponseDataItem struct {
	ServiceOrderSn *string `json:"service_order_sn,omitempty"`
	SettleAmount *int64 `json:"settle_amount,omitempty"`
	SettleMonth *string `json:"settle_month,omitempty"`
	SettleTime *string `json:"settle_time,omitempty"`
	UnsettleAmount *int64 `json:"unsettle_amount,omitempty"`
	ServiceName *string `json:"service_name,omitempty"`
	OrderType *int `json:"order_type,omitempty"`
}
