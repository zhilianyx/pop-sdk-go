package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttOrderLogisticDeleteRequest struct {
	pop.BaseRequest
	OrderSn *string `json:"orderSn,omitempty"`
	SubOrderSnList []*string `json:"subOrderSnList,omitempty"`
	WaybillNo *string `json:"waybillNo,omitempty"`
}

func (r *PddKttOrderLogisticDeleteRequest) GetType() string { return "pdd.ktt.order.logistic.delete" }

func (r *PddKttOrderLogisticDeleteRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "orderSn", r.OrderSn)
	pop.SetParam(m, "subOrderSnList", r.SubOrderSnList)
	pop.SetParam(m, "waybillNo", r.WaybillNo)
	return m
}
