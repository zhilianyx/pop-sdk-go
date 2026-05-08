package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddEinvoiceInfoQueryRequest struct {
	pop.BaseRequest
	EndTime *int64 `json:"end_time,omitempty"`
	InvoiceType *int `json:"invoice_type,omitempty"`
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	StartTime *int64 `json:"start_time,omitempty"`
}

func (r *PddEinvoiceInfoQueryRequest) GetType() string { return "pdd.einvoice.info.query" }

func (r *PddEinvoiceInfoQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "end_time", r.EndTime)
	pop.SetParam(m, "invoice_type", r.InvoiceType)
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "start_time", r.StartTime)
	return m
}
