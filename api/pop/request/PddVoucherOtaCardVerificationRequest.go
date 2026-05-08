package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddVoucherOtaCardVerificationRequest struct {
	pop.BaseRequest
	CardNo *string `json:"card_no,omitempty"`
	StoreId *int64 `json:"store_id,omitempty"`
	StoreName *string `json:"store_name,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
}

func (r *PddVoucherOtaCardVerificationRequest) GetType() string { return "pdd.voucher.ota.card.verification" }

func (r *PddVoucherOtaCardVerificationRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "card_no", r.CardNo)
	pop.SetParam(m, "store_id", r.StoreId)
	pop.SetParam(m, "store_name", r.StoreName)
	pop.SetParam(m, "order_sn", r.OrderSn)
	return m
}
