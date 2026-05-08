package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddVoucherOtaCardPrepareVerificationRequest struct {
	pop.BaseRequest
	Request *PddVoucherOtaCardPrepareVerificationRequestRequest `json:"request,omitempty"`
}

func (r *PddVoucherOtaCardPrepareVerificationRequest) GetType() string { return "pdd.voucher.ota.card.prepare.verification" }

func (r *PddVoucherOtaCardPrepareVerificationRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddVoucherOtaCardPrepareVerificationRequestRequest struct {
	CardNo *string `json:"card_no,omitempty"`
	StoreId *int64 `json:"store_id,omitempty"`
}
