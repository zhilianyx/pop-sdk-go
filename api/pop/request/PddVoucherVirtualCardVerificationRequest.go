package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddVoucherVirtualCardVerificationRequest struct {
	pop.BaseRequest
	OrderSn *string `json:"order_sn,omitempty"`
	VoucherDataList []PddVoucherVirtualCardVerificationRequestVoucherDataListItem `json:"voucher_data_list,omitempty"`
}

func (r *PddVoucherVirtualCardVerificationRequest) GetType() string { return "pdd.voucher.virtual.card.verification" }

func (r *PddVoucherVirtualCardVerificationRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "voucher_data_list", r.VoucherDataList)
	return m
}

type PddVoucherVirtualCardVerificationRequestVoucherDataListItem struct {
	OutTransNo *string `json:"out_trans_no,omitempty"`
	VoucherTime *int64 `json:"voucher_time,omitempty"`
	VoucherStatus *int `json:"voucher_status,omitempty"`
	VoucherNo *string `json:"voucher_no,omitempty"`
}
