package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddFinanceBalanceDailyBillUrlGetResponse struct {
	pop.PopBaseResponse
	FinanceBalanceDailyBillUrlGetResponse *PddFinanceBalanceDailyBillUrlGetResponseFinanceBalanceDailyBillUrlGetResponse `json:"finance_balance_daily_bill_url_get_response,omitempty"`
}

type PddFinanceBalanceDailyBillUrlGetResponseFinanceBalanceDailyBillUrlGetResponse struct {
	DownloadUrl *string `json:"download_url,omitempty"`
}
