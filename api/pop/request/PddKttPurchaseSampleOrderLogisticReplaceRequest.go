package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttPurchaseSampleOrderLogisticReplaceRequest struct {
	pop.BaseRequest
	Request *PddKttPurchaseSampleOrderLogisticReplaceRequestRequest `json:"request,omitempty"`
}

func (r *PddKttPurchaseSampleOrderLogisticReplaceRequest) GetType() string { return "pdd.ktt.purchase.sample.order.logistic.replace" }

func (r *PddKttPurchaseSampleOrderLogisticReplaceRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddKttPurchaseSampleOrderLogisticReplaceRequestRequest struct {
	NewLogisticsId *int `json:"new_logistics_id,omitempty"`
	NewLogisticsName *string `json:"new_logistics_name,omitempty"`
	NewWaybillNo *string `json:"new_waybill_no,omitempty"`
	OldWaybillNo *string `json:"old_waybill_no,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
}
