package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddEinvoiceQueryMallRegisterOrderResponse struct {
	pop.PopBaseResponse
	Response *PddEinvoiceQueryMallRegisterOrderResponseResponse `json:"response,omitempty"`
}

type PddEinvoiceQueryMallRegisterOrderResponseResponse struct {
	Code *int `json:"code,omitempty"`
	Message *string `json:"message,omitempty"`
	Result *PddEinvoiceQueryMallRegisterOrderResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddEinvoiceQueryMallRegisterOrderResponseResponseResult struct {
	Data []PddEinvoiceQueryMallRegisterOrderResponseResponseResultDataItem `json:"data,omitempty"`
	TotalCount *int `json:"totalCount,omitempty"`
}

type PddEinvoiceQueryMallRegisterOrderResponseResponseResultDataItem struct {
	ContactEmail *string `json:"contactEmail,omitempty"`
	Contacter *string `json:"contacter,omitempty"`
	ContactMobile *string `json:"contactMobile,omitempty"`
	CreateTime *int64 `json:"createTime,omitempty"`
	DiskCount *int `json:"diskCount,omitempty"`
	DiskType *int `json:"diskType,omitempty"`
	EventSerialNo *string `json:"eventSerialNo,omitempty"`
	ExpirationEndTime *int64 `json:"expirationEndTime,omitempty"`
	ExpirationStartTime *int64 `json:"expirationStartTime,omitempty"`
	MallId *string `json:"mallId,omitempty"`
	OrderId *string `json:"orderId,omitempty"`
	RegisterId *string `json:"registerId,omitempty"`
	RegisterStatus *int `json:"registerStatus,omitempty"`
	TaxOffice *string `json:"taxOffice,omitempty"`
	TaxpayerCode *string `json:"taxpayerCode,omitempty"`
	TaxpayerName *string `json:"taxpayerName,omitempty"`
	DepositoryType *int `json:"depositoryType,omitempty"`
	OrderType *int `json:"orderType,omitempty"`
	TaxOfficeCode *int `json:"taxOfficeCode,omitempty"`
}
