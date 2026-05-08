package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTrainCallbackCancelHbResultRequest struct {
	pop.BaseRequest
	Code *int `json:"code,omitempty"`
	Msg *string `json:"msg,omitempty"`
	OrderId *string `json:"order_id,omitempty"`
	PddOrderId *string `json:"pdd_order_id,omitempty"`
	RequestId *string `json:"request_id,omitempty"`
	Status *bool `json:"status,omitempty"`
}

func (r *PddTrainCallbackCancelHbResultRequest) GetType() string { return "pdd.train.callback.cancel.hb.result" }

func (r *PddTrainCallbackCancelHbResultRequest) GetPlatform() int { return 1 }

func (r *PddTrainCallbackCancelHbResultRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "code", r.Code)
	pop.SetParam(m, "msg", r.Msg)
	pop.SetParam(m, "order_id", r.OrderId)
	pop.SetParam(m, "pdd_order_id", r.PddOrderId)
	pop.SetParam(m, "request_id", r.RequestId)
	pop.SetParam(m, "status", r.Status)
	return m
}
