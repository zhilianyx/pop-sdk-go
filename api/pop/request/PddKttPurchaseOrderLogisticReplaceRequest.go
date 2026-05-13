package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttPurchaseOrderLogisticReplaceRequest struct {
	pop.BaseRequest
	NewLogisticsId *int `json:"new_logistics_id,omitempty"`
	NewLogisticsName *string `json:"new_logistics_name,omitempty"`
	NewWaybillNo *string `json:"new_waybill_no,omitempty"`
	OldWaybillNo *string `json:"old_waybill_no,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	SubOrderSnList []*string `json:"sub_order_sn_list,omitempty"`
}

func (r *PddKttPurchaseOrderLogisticReplaceRequest) GetType() string { return "pdd.ktt.purchase.order.logistic.replace" }

func (r *PddKttPurchaseOrderLogisticReplaceRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "new_logistics_id", r.NewLogisticsId)
	pop.SetParam(m, "new_logistics_name", r.NewLogisticsName)
	pop.SetParam(m, "new_waybill_no", r.NewWaybillNo)
	pop.SetParam(m, "old_waybill_no", r.OldWaybillNo)
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "sub_order_sn_list", r.SubOrderSnList)
	return m
}
