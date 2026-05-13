package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddMilleQueryBuyOrderSplitBillAmountResponse struct {
	pop.PopBaseResponse
	Response *PddMilleQueryBuyOrderSplitBillAmountResponseResponse `json:"response,omitempty"`
}

type PddMilleQueryBuyOrderSplitBillAmountResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddMilleQueryBuyOrderSplitBillAmountResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddMilleQueryBuyOrderSplitBillAmountResponseResponseResult struct {
	ResultList []PddMilleQueryBuyOrderSplitBillAmountResponseResponseResultResultListItem `json:"resultList,omitempty"`
}

type PddMilleQueryBuyOrderSplitBillAmountResponseResponseResultResultListItem struct {
	OrderAmount *int64 `json:"orderAmount,omitempty"`
	OrderSn *string `json:"orderSn,omitempty"`
	OrderType *int `json:"orderType,omitempty"`
	ResellerMallId *int64 `json:"resellerMallId,omitempty"`
}
