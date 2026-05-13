package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTrainCancelHbOrderRequest struct {
	pop.BaseRequest
	HbOrderId *string `json:"hb_order_id,omitempty"`
	OrderId *string `json:"order_id,omitempty"`
	PddOrderId *string `json:"pdd_order_id,omitempty"`
	RequestId *string `json:"request_id,omitempty"`
}

func (r *PddTrainCancelHbOrderRequest) GetType() string { return "pdd.train.cancel.hb.order" }

func (r *PddTrainCancelHbOrderRequest) GetPlatform() int { return 1 }

func (r *PddTrainCancelHbOrderRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "hb_order_id", r.HbOrderId)
	pop.SetParam(m, "order_id", r.OrderId)
	pop.SetParam(m, "pdd_order_id", r.PddOrderId)
	pop.SetParam(m, "request_id", r.RequestId)
	return m
}
