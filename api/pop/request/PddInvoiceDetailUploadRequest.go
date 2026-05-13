package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddInvoiceDetailUploadRequest struct {
	pop.BaseRequest
	ApplicationId *int64 `json:"application_id,omitempty"`
	BusinessType *int `json:"business_type,omitempty"`
	CheckCode *string `json:"check_code,omitempty"`
	InvoiceAmount *int64 `json:"invoice_amount,omitempty"`
	InvoiceCategory *int `json:"invoice_category,omitempty"`
	InvoiceCode *string `json:"invoice_code,omitempty"`
	InvoiceFileContent *string `json:"invoice_file_content,omitempty"`
	InvoiceItemList []PddInvoiceDetailUploadRequestInvoiceItemListItem `json:"invoice_item_list,omitempty"`
	InvoiceKind *int `json:"invoice_kind,omitempty"`
	InvoiceNo *string `json:"invoice_no,omitempty"`
	InvoiceTime *int64 `json:"invoice_time,omitempty"`
	InvoiceType *int `json:"invoice_type,omitempty"`
	Memo *string `json:"memo,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	OriginalInvoiceCode *string `json:"original_invoice_code,omitempty"`
	OriginalInvoiceNo *string `json:"original_invoice_no,omitempty"`
	PaperShippingId *int `json:"paper_shipping_id,omitempty"`
	PaperTrackingNumber *string `json:"paper_tracking_number,omitempty"`
	PayeeOperator *string `json:"payee_operator,omitempty"`
	PayerAccount *string `json:"payer_account,omitempty"`
	PayerAddress *string `json:"payer_address,omitempty"`
	PayerBank *string `json:"payer_bank,omitempty"`
	PayerName *string `json:"payer_name,omitempty"`
	PayerPhone *string `json:"payer_phone,omitempty"`
	PayerRegisterNo *string `json:"payer_register_no,omitempty"`
	ProductName *string `json:"product_name,omitempty"`
	Quantity *string `json:"quantity,omitempty"`
	SellerName *string `json:"seller_name,omitempty"`
	SellerRegisterNo *string `json:"seller_register_no,omitempty"`
	Specification *string `json:"specification,omitempty"`
	SumPrice *int64 `json:"sum_price,omitempty"`
	SumTax *int `json:"sum_tax,omitempty"`
	TaxRate *int `json:"tax_rate,omitempty"`
	Unit *string `json:"unit,omitempty"`
}

func (r *PddInvoiceDetailUploadRequest) GetType() string { return "pdd.invoice.detail.upload" }

func (r *PddInvoiceDetailUploadRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "application_id", r.ApplicationId)
	pop.SetParam(m, "business_type", r.BusinessType)
	pop.SetParam(m, "check_code", r.CheckCode)
	pop.SetParam(m, "invoice_amount", r.InvoiceAmount)
	pop.SetParam(m, "invoice_category", r.InvoiceCategory)
	pop.SetParam(m, "invoice_code", r.InvoiceCode)
	pop.SetParam(m, "invoice_file_content", r.InvoiceFileContent)
	pop.SetParam(m, "invoice_item_list", r.InvoiceItemList)
	pop.SetParam(m, "invoice_kind", r.InvoiceKind)
	pop.SetParam(m, "invoice_no", r.InvoiceNo)
	pop.SetParam(m, "invoice_time", r.InvoiceTime)
	pop.SetParam(m, "invoice_type", r.InvoiceType)
	pop.SetParam(m, "memo", r.Memo)
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "original_invoice_code", r.OriginalInvoiceCode)
	pop.SetParam(m, "original_invoice_no", r.OriginalInvoiceNo)
	pop.SetParam(m, "paper_shipping_id", r.PaperShippingId)
	pop.SetParam(m, "paper_tracking_number", r.PaperTrackingNumber)
	pop.SetParam(m, "payee_operator", r.PayeeOperator)
	pop.SetParam(m, "payer_account", r.PayerAccount)
	pop.SetParam(m, "payer_address", r.PayerAddress)
	pop.SetParam(m, "payer_bank", r.PayerBank)
	pop.SetParam(m, "payer_name", r.PayerName)
	pop.SetParam(m, "payer_phone", r.PayerPhone)
	pop.SetParam(m, "payer_register_no", r.PayerRegisterNo)
	pop.SetParam(m, "product_name", r.ProductName)
	pop.SetParam(m, "quantity", r.Quantity)
	pop.SetParam(m, "seller_name", r.SellerName)
	pop.SetParam(m, "seller_register_no", r.SellerRegisterNo)
	pop.SetParam(m, "specification", r.Specification)
	pop.SetParam(m, "sum_price", r.SumPrice)
	pop.SetParam(m, "sum_tax", r.SumTax)
	pop.SetParam(m, "tax_rate", r.TaxRate)
	pop.SetParam(m, "unit", r.Unit)
	return m
}

type PddInvoiceDetailUploadRequestInvoiceItemListItem struct {
	CheckCode *string `json:"check_code,omitempty"`
	InvoiceAmount *int64 `json:"invoice_amount,omitempty"`
	InvoiceCode *string `json:"invoice_code,omitempty"`
	InvoiceFileContent *string `json:"invoice_file_content,omitempty"`
	InvoiceNo *string `json:"invoice_no,omitempty"`
	OriginalInvoiceCode *string `json:"original_invoice_code,omitempty"`
	OriginalInvoiceNo *string `json:"original_invoice_no,omitempty"`
	ProductName *string `json:"product_name,omitempty"`
	Quantity *string `json:"quantity,omitempty"`
	Specification *string `json:"specification,omitempty"`
	Unit *string `json:"unit,omitempty"`
}
