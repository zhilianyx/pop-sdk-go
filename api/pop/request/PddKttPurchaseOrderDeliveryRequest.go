package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttPurchaseOrderDeliveryRequest struct {
	pop.BaseRequest
	LogisticsId *int `json:"logistics_id,omitempty"`
	LogisticsName *string `json:"logistics_name,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	SubOrderSnList []*string `json:"sub_order_sn_list,omitempty"`
	WaybillNo *string `json:"waybill_no,omitempty"`
}

func (r *PddKttPurchaseOrderDeliveryRequest) GetType() string { return "pdd.ktt.purchase.order.delivery" }

func (r *PddKttPurchaseOrderDeliveryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "logistics_id", r.LogisticsId)
	pop.SetParam(m, "logistics_name", r.LogisticsName)
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "sub_order_sn_list", r.SubOrderSnList)
	pop.SetParam(m, "waybill_no", r.WaybillNo)
	return m
}
