package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddInvoiceDetailInvalidRequest struct {
	pop.BaseRequest
	OrderSn *string `json:"order_sn,omitempty"`
}

func (r *PddInvoiceDetailInvalidRequest) GetType() string { return "pdd.invoice.detail.invalid" }

func (r *PddInvoiceDetailInvalidRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn", r.OrderSn)
	return m
}
