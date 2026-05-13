package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddVoucherVoucherComplainResponse struct {
	pop.PopBaseResponse
	VoucherVoucherComplainResponse *PddVoucherVoucherComplainResponseVoucherVoucherComplainResponse `json:"voucher_voucher_complain_response,omitempty"`
}

type PddVoucherVoucherComplainResponseVoucherVoucherComplainResponse struct {
	IsSuccess *bool `json:"is_success,omitempty"`
}
