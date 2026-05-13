package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTrainCallbackChangeConfirmRequest struct {
	pop.BaseRequest
	Code *int `json:"code,omitempty"`
	CrhOrderId *string `json:"crh_order_id,omitempty"`
	GateNo *string `json:"gate_no,omitempty"`
	Msg *string `json:"msg,omitempty"`
	NewPassengers []PddTrainCallbackChangeConfirmRequestNewPassengersItem `json:"new_passengers,omitempty"`
	OrderId *string `json:"order_id,omitempty"`
	PddOrderId *string `json:"pdd_order_id,omitempty"`
	VendorTime *string `json:"vendor_time,omitempty"`
}

func (r *PddTrainCallbackChangeConfirmRequest) GetType() string { return "pdd.train.callback.change.confirm" }

func (r *PddTrainCallbackChangeConfirmRequest) GetPlatform() int { return 1 }

func (r *PddTrainCallbackChangeConfirmRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "code", r.Code)
	pop.SetParam(m, "crh_order_id", r.CrhOrderId)
	pop.SetParam(m, "gate_no", r.GateNo)
	pop.SetParam(m, "msg", r.Msg)
	pop.SetParam(m, "new_passengers", r.NewPassengers)
	pop.SetParam(m, "order_id", r.OrderId)
	pop.SetParam(m, "pdd_order_id", r.PddOrderId)
	pop.SetParam(m, "vendor_time", r.VendorTime)
	return m
}

type PddTrainCallbackChangeConfirmRequestNewPassengersItem struct {
	NewSubOrderId *string `json:"new_sub_order_id,omitempty"`
	NewSubPddOrderId *string `json:"new_sub_pdd_order_id,omitempty"`
	OldSubOrderId *string `json:"old_sub_order_id,omitempty"`
	OldSubPddOrderId *string `json:"old_sub_pdd_order_id,omitempty"`
}
