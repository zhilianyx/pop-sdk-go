package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddEinvoiceIssueInvoiceResultCallbackRuihongRequest struct {
	pop.BaseRequest
	Data *PddEinvoiceIssueInvoiceResultCallbackRuihongRequestData `json:"data,omitempty"`
}

func (r *PddEinvoiceIssueInvoiceResultCallbackRuihongRequest) GetType() string { return "pdd.einvoice.issue.invoice.result.callback.ruihong" }

func (r *PddEinvoiceIssueInvoiceResultCallbackRuihongRequest) GetPlatform() int { return 1 }

func (r *PddEinvoiceIssueInvoiceResultCallbackRuihongRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "data", r.Data)
	return m
}

type PddEinvoiceIssueInvoiceResultCallbackRuihongRequestData struct {
	Code *string `json:"code,omitempty"`
	EinvoiceApiVersion *string `json:"einvoiceApiVersion,omitempty"`
	Invoice *PddEinvoiceIssueInvoiceResultCallbackRuihongRequestDataInvoice `json:"invoice,omitempty"`
	MallId *string `json:"mallId,omitempty"`
	Message *string `json:"message,omitempty"`
	OrderNo *string `json:"orderNo,omitempty"`
	SerialNo *string `json:"serialNo,omitempty"`
}

type PddEinvoiceIssueInvoiceResultCallbackRuihongRequestDataInvoice struct {
	CheckCode *string `json:"checkCode,omitempty"`
	Code *string `json:"code,omitempty"`
	CustomerAddress *string `json:"customerAddress,omitempty"`
	CustomerBankAccount *string `json:"customerBankAccount,omitempty"`
	CustomerBankName *string `json:"customerBankName,omitempty"`
	CustomerCode *string `json:"customerCode,omitempty"`
	CustomerName *string `json:"customerName,omitempty"`
	CustomerTel *string `json:"customerTel,omitempty"`
	Drawer *string `json:"drawer,omitempty"`
	FiscalCode *string `json:"fiscalCode,omitempty"`
	GenerateTime *string `json:"generateTime,omitempty"`
	InvPdf *string `json:"invPdf,omitempty"`
	Items []PddEinvoiceIssueInvoiceResultCallbackRuihongRequestDataInvoiceItemsItem `json:"items,omitempty"`
	NoTaxAmount *string `json:"noTaxAmount,omitempty"`
	OrderNo *string `json:"orderNo,omitempty"`
	Payee *string `json:"payee,omitempty"`
	PdfUnsignedUrl *string `json:"pdfUnsignedUrl,omitempty"`
	RelatedCode *string `json:"relatedCode,omitempty"`
	Remark *string `json:"remark,omitempty"`
	Reviewer *string `json:"reviewer,omitempty"`
	Status *string `json:"status,omitempty"`
	TaxAmount *string `json:"taxAmount,omitempty"`
	TaxDeviceNo *string `json:"taxDeviceNo,omitempty"`
	TaxpayerAddress *string `json:"taxpayerAddress,omitempty"`
	TaxpayerBankAccount *string `json:"taxpayerBankAccount,omitempty"`
	TaxpayerBankName *string `json:"taxpayerBankName,omitempty"`
	TaxpayerCode *string `json:"taxpayerCode,omitempty"`
	TaxpayerName *string `json:"taxpayerName,omitempty"`
	TaxpayerTel *string `json:"taxpayerTel,omitempty"`
	TotalAmount *string `json:"totalAmount,omitempty"`
	ValidReason *string `json:"validReason,omitempty"`
	ValidTime *string `json:"validTime,omitempty"`
	ViewUrl *string `json:"viewUrl,omitempty"`
	CipherText *string `json:"cipherText,omitempty"`
	QrCode *string `json:"qrCode,omitempty"`
}

type PddEinvoiceIssueInvoiceResultCallbackRuihongRequestDataInvoiceItemsItem struct {
	AddedValueTaxFlg *string `json:"addedValueTaxFlg,omitempty"`
	Amount *string `json:"amount,omitempty"`
	CatalogCode *string `json:"catalogCode,omitempty"`
	Code *string `json:"code,omitempty"`
	Name *string `json:"name,omitempty"`
	NoTaxAmount *string `json:"noTaxAmount,omitempty"`
	PreferentialPolicyFlg *string `json:"preferentialPolicyFlg,omitempty"`
	Price *string `json:"price,omitempty"`
	Quantity *string `json:"quantity,omitempty"`
	Spec *string `json:"spec,omitempty"`
	TaxAmount *string `json:"taxAmount,omitempty"`
	TaxRate *string `json:"taxRate,omitempty"`
	Type *string `json:"type,omitempty"`
	Uom *string `json:"uom,omitempty"`
	ZeroTaxRateFlg *string `json:"zeroTaxRateFlg,omitempty"`
}
