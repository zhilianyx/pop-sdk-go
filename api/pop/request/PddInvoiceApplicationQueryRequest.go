package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddInvoiceApplicationQueryRequest struct {
	pop.BaseRequest
	OrderSn *string `json:"order_sn,omitempty"`
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	QualityGoodsInvoice *int `json:"quality_goods_invoice,omitempty"`
	Status *int `json:"status,omitempty"`
	UpdateEndTime *int64 `json:"update_end_time,omitempty"`
	UpdateStartTime *int64 `json:"update_start_time,omitempty"`
}

func (r *PddInvoiceApplicationQueryRequest) GetType() string { return "pdd.invoice.application.query" }

func (r *PddInvoiceApplicationQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "quality_goods_invoice", r.QualityGoodsInvoice)
	pop.SetParam(m, "status", r.Status)
	pop.SetParam(m, "update_end_time", r.UpdateEndTime)
	pop.SetParam(m, "update_start_time", r.UpdateStartTime)
	return m
}
