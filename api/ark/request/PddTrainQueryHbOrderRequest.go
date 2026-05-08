package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTrainQueryHbOrderRequest struct {
	pop.BaseRequest
	HbOrderId *string `json:"hb_order_id,omitempty"`
	OrderId *string `json:"order_id,omitempty"`
	PddOrderId *string `json:"pdd_order_id,omitempty"`
	RequestId *string `json:"request_id,omitempty"`
}

func (r *PddTrainQueryHbOrderRequest) GetType() string { return "pdd.train.query.hb.order" }

func (r *PddTrainQueryHbOrderRequest) GetPlatform() int { return 1 }

func (r *PddTrainQueryHbOrderRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "hb_order_id", r.HbOrderId)
	pop.SetParam(m, "order_id", r.OrderId)
	pop.SetParam(m, "pdd_order_id", r.PddOrderId)
	pop.SetParam(m, "request_id", r.RequestId)
	return m
}
