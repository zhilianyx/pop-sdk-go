package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddQrpayPayeeRegisterRequest struct {
	pop.BaseRequest
	PayeeList []PddQrpayPayeeRegisterRequestPayeeListItem `json:"payee_list,omitempty"`
}

func (r *PddQrpayPayeeRegisterRequest) GetType() string { return "pdd.qrpay.payee.register" }

func (r *PddQrpayPayeeRegisterRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "payee_list", r.PayeeList)
	return m
}

type PddQrpayPayeeRegisterRequestPayeeListItem struct {
	Payee *string `json:"payee,omitempty"`
}
