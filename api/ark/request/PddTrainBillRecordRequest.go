package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTrainBillRecordRequest struct {
	pop.BaseRequest
	BookType *int `json:"book_type,omitempty"`
	ChangedTime *string `json:"changed_time,omitempty"`
	ChangeType *int `json:"change_type,omitempty"`
	ConfirmedTime *string `json:"confirmed_time,omitempty"`
	CrhAccount *int `json:"crh_account,omitempty"`
	CrhOrder *string `json:"crh_order,omitempty"`
	SubCrhOrder *string `json:"sub_crh_order,omitempty"`
	Date *string `json:"date,omitempty"`
	OrderId *string `json:"order_id,omitempty"`
	SubOrderId *string `json:"sub_order_id,omitempty"`
	PddOrderId *string `json:"pdd_order_id,omitempty"`
	SubPddOrderId *string `json:"sub_pdd_order_id,omitempty"`
	ReturnedTime *string `json:"returned_time,omitempty"`
	ServiceAmount *int64 `json:"service_amount,omitempty"`
	ServicePrice *int64 `json:"service_price,omitempty"`
	TicketStatus *int `json:"ticket_status,omitempty"`
	Version *int64 `json:"version,omitempty"`
}

func (r *PddTrainBillRecordRequest) GetType() string { return "pdd.train.bill.record" }

func (r *PddTrainBillRecordRequest) GetPlatform() int { return 1 }

func (r *PddTrainBillRecordRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "book_type", r.BookType)
	pop.SetParam(m, "changed_time", r.ChangedTime)
	pop.SetParam(m, "change_type", r.ChangeType)
	pop.SetParam(m, "confirmed_time", r.ConfirmedTime)
	pop.SetParam(m, "crh_account", r.CrhAccount)
	pop.SetParam(m, "crh_order", r.CrhOrder)
	pop.SetParam(m, "sub_crh_order", r.SubCrhOrder)
	pop.SetParam(m, "date", r.Date)
	pop.SetParam(m, "order_id", r.OrderId)
	pop.SetParam(m, "sub_order_id", r.SubOrderId)
	pop.SetParam(m, "pdd_order_id", r.PddOrderId)
	pop.SetParam(m, "sub_pdd_order_id", r.SubPddOrderId)
	pop.SetParam(m, "returned_time", r.ReturnedTime)
	pop.SetParam(m, "service_amount", r.ServiceAmount)
	pop.SetParam(m, "service_price", r.ServicePrice)
	pop.SetParam(m, "ticket_status", r.TicketStatus)
	pop.SetParam(m, "version", r.Version)
	return m
}
