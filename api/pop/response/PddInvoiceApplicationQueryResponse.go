package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddInvoiceApplicationQueryResponse struct {
	pop.PopBaseResponse
	InvoiceApplicationQueryResponse *PddInvoiceApplicationQueryResponseInvoiceApplicationQueryResponse `json:"invoice_application_query_response,omitempty"`
}

type PddInvoiceApplicationQueryResponseInvoiceApplicationQueryResponse struct {
	InvoiceApplicationList []PddInvoiceApplicationQueryResponseInvoiceApplicationQueryResponseInvoiceApplicationListItem `json:"invoice_application_list,omitempty"`
}

type PddInvoiceApplicationQueryResponseInvoiceApplicationQueryResponseInvoiceApplicationListItem struct {
	ApplicationStatus *int `json:"application_status,omitempty"`
	ApplyTime *int `json:"apply_time,omitempty"`
	BusinessType *int `json:"business_type,omitempty"`
	InvoiceAmount *string `json:"invoice_amount,omitempty"`
	InvoiceKind *int `json:"invoice_kind,omitempty"`
	InvoiceType *int `json:"invoice_type,omitempty"`
	InvoiceWay *int `json:"invoice_way,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	Memo *string `json:"memo,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	PayerAccount *string `json:"payer_account,omitempty"`
	PayerAddress *string `json:"payer_address,omitempty"`
	PayerBank *string `json:"payer_bank,omitempty"`
	PayerName *string `json:"payer_name,omitempty"`
	PayerPhone *string `json:"payer_phone,omitempty"`
	PayerRegisterNo *string `json:"payer_register_no,omitempty"`
	QualityGoodsInvoice *int `json:"quality_goods_invoice,omitempty"`
	Reason *string `json:"reason,omitempty"`
	SumPrice *string `json:"sum_price,omitempty"`
	SumTax *string `json:"sum_tax,omitempty"`
	TaxRate *string `json:"tax_rate,omitempty"`
	TriggerStatus *int `json:"trigger_status,omitempty"`
}
