package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddQrpayPayeeRegisterResponse struct {
	pop.PopBaseResponse
	QrpayPayeeRegisterResponse *PddQrpayPayeeRegisterResponseQrpayPayeeRegisterResponse `json:"qrpay_payee_register_response,omitempty"`
}

type PddQrpayPayeeRegisterResponseQrpayPayeeRegisterResponse struct {
	PayeeResultList []PddQrpayPayeeRegisterResponseQrpayPayeeRegisterResponsePayeeResultListItem `json:"payee_result_list,omitempty"`
}

type PddQrpayPayeeRegisterResponseQrpayPayeeRegisterResponsePayeeResultListItem struct {
	Payee *string `json:"payee,omitempty"`
	PayeeId *int64 `json:"payee_id,omitempty"`
	QrImageUrl *string `json:"qr_image_url,omitempty"`
	QrPayPageUrl *string `json:"qr_pay_page_url,omitempty"`
}
