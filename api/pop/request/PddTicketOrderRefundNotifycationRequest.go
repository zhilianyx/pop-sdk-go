package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTicketOrderRefundNotifycationRequest struct {
	pop.BaseRequest
	OrderNo *string `json:"order_no,omitempty"`
	RefundAmount *int64 `json:"refund_amount,omitempty"`
	RejectReason *string `json:"reject_reason,omitempty"`
	SerialNo *string `json:"serial_no,omitempty"`
	Status *int `json:"status,omitempty"`
}

func (r *PddTicketOrderRefundNotifycationRequest) GetType() string { return "pdd.ticket.order.refund.notifycation" }

func (r *PddTicketOrderRefundNotifycationRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_no", r.OrderNo)
	pop.SetParam(m, "refund_amount", r.RefundAmount)
	pop.SetParam(m, "reject_reason", r.RejectReason)
	pop.SetParam(m, "serial_no", r.SerialNo)
	pop.SetParam(m, "status", r.Status)
	return m
}
