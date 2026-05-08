package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTrainLockGrabOrderRequest struct {
	pop.BaseRequest
	OrderId *string `json:"order_id,omitempty"`
	PddOrderId *string `json:"pdd_order_id,omitempty"`
	RequestId *string `json:"request_id,omitempty"`
}

func (r *PddTrainLockGrabOrderRequest) GetType() string { return "pdd.train.lock.grab.order" }

func (r *PddTrainLockGrabOrderRequest) GetPlatform() int { return 1 }

func (r *PddTrainLockGrabOrderRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_id", r.OrderId)
	pop.SetParam(m, "pdd_order_id", r.PddOrderId)
	pop.SetParam(m, "request_id", r.RequestId)
	return m
}
