package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddFinanceBalanceDailyBillUrlGetRequest struct {
	pop.BaseRequest
	BillDate *string `json:"bill_date,omitempty"`
}

func (r *PddFinanceBalanceDailyBillUrlGetRequest) GetType() string { return "pdd.finance.balance.daily.bill.url.get" }

func (r *PddFinanceBalanceDailyBillUrlGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "bill_date", r.BillDate)
	return m
}
