package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsTicketNotifyRequest struct {
	pop.BaseRequest
	AttachPathList []*string `json:"attach_path_list,omitempty"`
	CompensateAmount *int64 `json:"compensate_amount,omitempty"`
	CompensateState *int `json:"compensate_state,omitempty"`
	Duty *int `json:"duty,omitempty"`
	ExpressDealer *string `json:"express_dealer,omitempty"`
	ExpressDealerContact *string `json:"express_dealer_contact,omitempty"`
	HandleResult *string `json:"handle_result,omitempty"`
	ReplyCallResult *string `json:"reply_call_result,omitempty"`
	ReplyType *int `json:"reply_type,omitempty"`
	SignState *int `json:"sign_state,omitempty"`
	TicketId *int64 `json:"ticket_id,omitempty"`
	WaybillNo *string `json:"waybill_no,omitempty"`
}

func (r *PddLogisticsTicketNotifyRequest) GetType() string { return "pdd.logistics.ticket.notify" }

func (r *PddLogisticsTicketNotifyRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "attach_path_list", r.AttachPathList)
	pop.SetParam(m, "compensate_amount", r.CompensateAmount)
	pop.SetParam(m, "compensate_state", r.CompensateState)
	pop.SetParam(m, "duty", r.Duty)
	pop.SetParam(m, "express_dealer", r.ExpressDealer)
	pop.SetParam(m, "express_dealer_contact", r.ExpressDealerContact)
	pop.SetParam(m, "handle_result", r.HandleResult)
	pop.SetParam(m, "reply_call_result", r.ReplyCallResult)
	pop.SetParam(m, "reply_type", r.ReplyType)
	pop.SetParam(m, "sign_state", r.SignState)
	pop.SetParam(m, "ticket_id", r.TicketId)
	pop.SetParam(m, "waybill_no", r.WaybillNo)
	return m
}
