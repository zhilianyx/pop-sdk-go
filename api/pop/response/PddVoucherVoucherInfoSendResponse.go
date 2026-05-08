package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddVoucherVoucherInfoSendResponse struct {
	pop.PopBaseResponse
	VoucherVoucherInfoSendResponse *PddVoucherVoucherInfoSendResponseVoucherVoucherInfoSendResponse `json:"voucher_voucher_info_send_response,omitempty"`
}

type PddVoucherVoucherInfoSendResponseVoucherVoucherInfoSendResponse struct {
	IsSuccess *bool `json:"is_success,omitempty"`
}
