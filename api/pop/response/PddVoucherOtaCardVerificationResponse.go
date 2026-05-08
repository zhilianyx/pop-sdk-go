package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddVoucherOtaCardVerificationResponse struct {
	pop.PopBaseResponse
	VoucherOtaCardVerificationResponse *PddVoucherOtaCardVerificationResponseVoucherOtaCardVerificationResponse `json:"voucher_ota_card_verification_response,omitempty"`
}

type PddVoucherOtaCardVerificationResponseVoucherOtaCardVerificationResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddVoucherOtaCardVerificationResponseVoucherOtaCardVerificationResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddVoucherOtaCardVerificationResponseVoucherOtaCardVerificationResponseResult struct {
	CardNo *string `json:"card_no,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	Status *int `json:"status,omitempty"`
	StoreId *int64 `json:"store_id,omitempty"`
	StoreName *string `json:"store_name,omitempty"`
	VerificationTime *string `json:"verification_time,omitempty"`
}
