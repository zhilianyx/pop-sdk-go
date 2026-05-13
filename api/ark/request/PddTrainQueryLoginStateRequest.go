package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTrainQueryLoginStateRequest struct {
	pop.BaseRequest
	OrderId *string `json:"order_id,omitempty"`
	PddOrderId *string `json:"pdd_order_id,omitempty"`
	RequestId *string `json:"request_id,omitempty"`
}

func (r *PddTrainQueryLoginStateRequest) GetType() string { return "pdd.train.query.login.state" }

func (r *PddTrainQueryLoginStateRequest) GetPlatform() int { return 1 }

func (r *PddTrainQueryLoginStateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_id", r.OrderId)
	pop.SetParam(m, "pdd_order_id", r.PddOrderId)
	pop.SetParam(m, "request_id", r.RequestId)
	return m
}
