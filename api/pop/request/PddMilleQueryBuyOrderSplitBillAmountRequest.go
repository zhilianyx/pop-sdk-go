package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddMilleQueryBuyOrderSplitBillAmountRequest struct {
	pop.BaseRequest
	Request *PddMilleQueryBuyOrderSplitBillAmountRequestRequest `json:"request,omitempty"`
}

func (r *PddMilleQueryBuyOrderSplitBillAmountRequest) GetType() string { return "pdd.mille.query.buy.order.split.bill.amount" }

func (r *PddMilleQueryBuyOrderSplitBillAmountRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddMilleQueryBuyOrderSplitBillAmountRequestRequest struct {
	OrderSnList []*string `json:"orderSnList,omitempty"`
}
