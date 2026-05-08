package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddEinvoiceInfoQueryResponse struct {
	pop.PopBaseResponse
	EinvoiceInfoQueryResponse *PddEinvoiceInfoQueryResponseEinvoiceInfoQueryResponse `json:"einvoice_info_query_response,omitempty"`
}

type PddEinvoiceInfoQueryResponseEinvoiceInfoQueryResponse struct {
	InvoiceInfoList []PddEinvoiceInfoQueryResponseEinvoiceInfoQueryResponseInvoiceInfoListItem `json:"invoice_info_list,omitempty"`
}

type PddEinvoiceInfoQueryResponseEinvoiceInfoQueryResponseInvoiceInfoListItem struct {
	BuyerAddress *string `json:"buyer_address,omitempty"`
	BuyerBankAccount *string `json:"buyer_bank_account,omitempty"`
	BuyerBankName *string `json:"buyer_bank_name,omitempty"`
	BuyerName *string `json:"buyer_name,omitempty"`
	BuyerPhoneNumber *string `json:"buyer_phone_number,omitempty"`
	BuyerTaxNo *string `json:"buyer_tax_no,omitempty"`
	Checker *string `json:"checker,omitempty"`
	CreateTime *int64 `json:"create_time,omitempty"`
	Drawer *string `json:"drawer,omitempty"`
	InvoiceCode *string `json:"invoice_code,omitempty"`
	InvoiceItemList []PddEinvoiceInfoQueryResponseEinvoiceInfoQueryResponseInvoiceInfoListItemInvoiceItemListItem `json:"invoice_item_list,omitempty"`
	InvoiceNo *string `json:"invoice_no,omitempty"`
	InvoiceTime *int64 `json:"invoice_time,omitempty"`
	InvoiceType *int `json:"invoice_type,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	OriginalInvoiceCode *string `json:"original_invoice_code,omitempty"`
	OriginalInvoiceNo *string `json:"original_invoice_no,omitempty"`
	Payee *string `json:"payee,omitempty"`
	PdfPath *string `json:"pdf_path,omitempty"`
	Remark *string `json:"remark,omitempty"`
	SellerAddress *string `json:"seller_address,omitempty"`
	SellerBankAccount *string `json:"seller_bank_account,omitempty"`
	SellerBankName *string `json:"seller_bank_name,omitempty"`
	SellerName *string `json:"seller_name,omitempty"`
	SellerPhoneNumber *string `json:"seller_phone_number,omitempty"`
	SellerTaxNo *string `json:"seller_tax_no,omitempty"`
	TotalAmount *int64 `json:"total_amount,omitempty"`
	TotalPrice *int64 `json:"total_price,omitempty"`
	TotalTaxAmount *int64 `json:"total_tax_amount,omitempty"`
}

type PddEinvoiceInfoQueryResponseEinvoiceInfoQueryResponseInvoiceInfoListItemInvoiceItemListItem struct {
	Amount *int64 `json:"amount,omitempty"`
	CatalogCode *string `json:"catalog_code,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	NoTaxAmount *int64 `json:"no_tax_amount,omitempty"`
	Price *int64 `json:"price,omitempty"`
	Quantity *int64 `json:"quantity,omitempty"`
	Specification *string `json:"specification,omitempty"`
	TaxRate *string `json:"tax_rate,omitempty"`
	TotalTax *int64 `json:"total_tax,omitempty"`
	Unit *string `json:"unit,omitempty"`
	ZeroTaxRateFlag *int `json:"zero_tax_rate_flag,omitempty"`
}
