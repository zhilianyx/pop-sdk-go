package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddVoucherPhysicalGoodsSendResponse struct {
	pop.PopBaseResponse
	VoucherPhysicalVoucherSendResponse *PddVoucherPhysicalGoodsSendResponseVoucherPhysicalVoucherSendResponse `json:"voucher_physical_voucher_send_response,omitempty"`
}

type PddVoucherPhysicalGoodsSendResponseVoucherPhysicalVoucherSendResponse struct {
	IsSuccess *bool `json:"is_success,omitempty"`
}
