package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTicketVerificationNotifycationRequest struct {
	pop.BaseRequest
	OrderNo *string `json:"order_no,omitempty"`
	VerifyTime *int64 `json:"verify_time,omitempty"`
}

func (r *PddTicketVerificationNotifycationRequest) GetType() string { return "pdd.ticket.verification.notifycation" }

func (r *PddTicketVerificationNotifycationRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_no", r.OrderNo)
	pop.SetParam(m, "verify_time", r.VerifyTime)
	return m
}
