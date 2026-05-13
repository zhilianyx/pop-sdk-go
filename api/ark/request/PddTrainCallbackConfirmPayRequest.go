package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTrainCallbackConfirmPayRequest struct {
	pop.BaseRequest
	Code *int `json:"code,omitempty"`
	CrhOrderId *string `json:"crh_order_id,omitempty"`
	GateNo *string `json:"gate_no,omitempty"`
	Msg *string `json:"msg,omitempty"`
	OrderId *string `json:"order_id,omitempty"`
	PddOrderId *string `json:"pdd_order_id,omitempty"`
	RequestId *string `json:"request_id,omitempty"`
	VendorTime *string `json:"vendor_time,omitempty"`
}

func (r *PddTrainCallbackConfirmPayRequest) GetType() string { return "pdd.train.callback.confirm.pay" }

func (r *PddTrainCallbackConfirmPayRequest) GetPlatform() int { return 1 }

func (r *PddTrainCallbackConfirmPayRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "code", r.Code)
	pop.SetParam(m, "crh_order_id", r.CrhOrderId)
	pop.SetParam(m, "gate_no", r.GateNo)
	pop.SetParam(m, "msg", r.Msg)
	pop.SetParam(m, "order_id", r.OrderId)
	pop.SetParam(m, "pdd_order_id", r.PddOrderId)
	pop.SetParam(m, "request_id", r.RequestId)
	pop.SetParam(m, "vendor_time", r.VendorTime)
	return m
}
