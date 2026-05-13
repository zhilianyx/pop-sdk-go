package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddEinvoiceQueryMallRegisterOrderRequest struct {
	pop.BaseRequest
	Data *PddEinvoiceQueryMallRegisterOrderRequestData `json:"data,omitempty"`
}

func (r *PddEinvoiceQueryMallRegisterOrderRequest) GetType() string { return "pdd.einvoice.query.mall.register.order" }

func (r *PddEinvoiceQueryMallRegisterOrderRequest) GetPlatform() int { return 1 }

func (r *PddEinvoiceQueryMallRegisterOrderRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "data", r.Data)
	return m
}

type PddEinvoiceQueryMallRegisterOrderRequestData struct {
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"pageSize,omitempty"`
	Request *PddEinvoiceQueryMallRegisterOrderRequestDataRequest `json:"request,omitempty"`
}

type PddEinvoiceQueryMallRegisterOrderRequestDataRequest struct {
	EinvoiceApiVersion *string `json:"einvoiceApiVersion,omitempty"`
	EndTime *int64 `json:"endTime,omitempty"`
	RegisterStatusList []*int `json:"registerStatusList,omitempty"`
	StartTime *int64 `json:"startTime,omitempty"`
}
