package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTrainCallbackRefundConfirmRequest struct {
	pop.BaseRequest
	CardNo *string `json:"card_no,omitempty"`
	Code *int `json:"code,omitempty"`
	Msg *string `json:"msg,omitempty"`
	Name *string `json:"name,omitempty"`
	PddOrderId *string `json:"pdd_order_id,omitempty"`
	RefundMoney *int64 `json:"refund_money,omitempty"`
	RefundType *int `json:"refund_type,omitempty"`
	RequestId *string `json:"request_id,omitempty"`
	SubOrderId *string `json:"sub_order_id,omitempty"`
	SubPddOrderId *string `json:"sub_pdd_order_id,omitempty"`
	VendorTime *string `json:"vendor_time,omitempty"`
}

func (r *PddTrainCallbackRefundConfirmRequest) GetType() string { return "pdd.train.callback.refund.confirm" }

func (r *PddTrainCallbackRefundConfirmRequest) GetPlatform() int { return 1 }

func (r *PddTrainCallbackRefundConfirmRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "card_no", r.CardNo)
	pop.SetParam(m, "code", r.Code)
	pop.SetParam(m, "msg", r.Msg)
	pop.SetParam(m, "name", r.Name)
	pop.SetParam(m, "pdd_order_id", r.PddOrderId)
	pop.SetParam(m, "refund_money", r.RefundMoney)
	pop.SetParam(m, "refund_type", r.RefundType)
	pop.SetParam(m, "request_id", r.RequestId)
	pop.SetParam(m, "sub_order_id", r.SubOrderId)
	pop.SetParam(m, "sub_pdd_order_id", r.SubPddOrderId)
	pop.SetParam(m, "vendor_time", r.VendorTime)
	return m
}
