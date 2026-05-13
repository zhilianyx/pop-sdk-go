package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddEinvoiceMallRegisterResultRequest struct {
	pop.BaseRequest
	Data *PddEinvoiceMallRegisterResultRequestData `json:"data,omitempty"`
}

func (r *PddEinvoiceMallRegisterResultRequest) GetType() string { return "pdd.einvoice.mall.register.result" }

func (r *PddEinvoiceMallRegisterResultRequest) GetPlatform() int { return 1 }

func (r *PddEinvoiceMallRegisterResultRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "data", r.Data)
	return m
}

type PddEinvoiceMallRegisterResultRequestData struct {
	EinvoiceApiVersion *string `json:"einvoiceApiVersion,omitempty"`
	EventSerialNo *string `json:"eventSerialNo,omitempty"`
	MallId *string `json:"mallId,omitempty"`
	RefuseReason *string `json:"refuseReason,omitempty"`
	RegisterId *string `json:"registerId,omitempty"`
	RegisterStatus *int `json:"registerStatus,omitempty"`
	TaxNo *string `json:"taxNo,omitempty"`
}
