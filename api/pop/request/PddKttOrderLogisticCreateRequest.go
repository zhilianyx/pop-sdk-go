package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttOrderLogisticCreateRequest struct {
	pop.BaseRequest
	LogisticsId *int `json:"logisticsId,omitempty"`
	LogisticsName *string `json:"logisticsName,omitempty"`
	OrderSn *string `json:"orderSn,omitempty"`
	SubOrderSnList []*string `json:"subOrderSnList,omitempty"`
	WaybillNo *string `json:"waybillNo,omitempty"`
}

func (r *PddKttOrderLogisticCreateRequest) GetType() string { return "pdd.ktt.order.logistic.create" }

func (r *PddKttOrderLogisticCreateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "logisticsId", r.LogisticsId)
	pop.SetParam(m, "logisticsName", r.LogisticsName)
	pop.SetParam(m, "orderSn", r.OrderSn)
	pop.SetParam(m, "subOrderSnList", r.SubOrderSnList)
	pop.SetParam(m, "waybillNo", r.WaybillNo)
	return m
}
