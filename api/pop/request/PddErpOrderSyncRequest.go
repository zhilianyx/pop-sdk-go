package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddErpOrderSyncRequest struct {
	pop.BaseRequest
	LogisticsId *int64 `json:"logistics_id,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	OrderState *int `json:"order_state,omitempty"`
	WaybillNo *string `json:"waybill_no,omitempty"`
}

func (r *PddErpOrderSyncRequest) GetType() string { return "pdd.erp.order.sync" }

func (r *PddErpOrderSyncRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "logistics_id", r.LogisticsId)
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "order_state", r.OrderState)
	pop.SetParam(m, "waybill_no", r.WaybillNo)
	return m
}
