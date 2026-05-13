package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddVoucherVoucherInfoSendRequest struct {
	pop.BaseRequest
	OrderSn *string `json:"order_sn,omitempty"`
	OutBizNo *string `json:"out_biz_no,omitempty"`
	VoucherList []PddVoucherVoucherInfoSendRequestVoucherListItem `json:"voucher_list,omitempty"`
}

func (r *PddVoucherVoucherInfoSendRequest) GetType() string { return "pdd.voucher.voucher.info.send" }

func (r *PddVoucherVoucherInfoSendRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "out_biz_no", r.OutBizNo)
	pop.SetParam(m, "voucher_list", r.VoucherList)
	return m
}

type PddVoucherVoucherInfoSendRequestVoucherListItem struct {
	VoucherId *string `json:"voucher_id,omitempty"`
	VoucherNo *string `json:"voucher_no,omitempty"`
}
