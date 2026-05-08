package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddVoucherVirtualCardVerificationResponse struct {
	pop.PopBaseResponse
	VoucherVoucherInfoVerifyResponse *PddVoucherVirtualCardVerificationResponseVoucherVoucherInfoVerifyResponse `json:"voucher_voucher_info_verify_response,omitempty"`
}

type PddVoucherVirtualCardVerificationResponseVoucherVoucherInfoVerifyResponse struct {
	OrderSn *string `json:"order_sn,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	VoucherList []PddVoucherVirtualCardVerificationResponseVoucherVoucherInfoVerifyResponseVoucherListItem `json:"voucher_list,omitempty"`
}

type PddVoucherVirtualCardVerificationResponseVoucherVoucherInfoVerifyResponseVoucherListItem struct {
	CardNo *string `json:"card_no,omitempty"`
	CardCode *string `json:"card_code,omitempty"`
	MarkPassword *string `json:"mark_password,omitempty"`
	Status *int `json:"status,omitempty"`
	RefundStatus *int `json:"refund_status,omitempty"`
	VerificationAt *int64 `json:"verification_at,omitempty"`
}
