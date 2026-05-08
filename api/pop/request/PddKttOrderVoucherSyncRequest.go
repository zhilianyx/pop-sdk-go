package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttOrderVoucherSyncRequest struct {
	pop.BaseRequest
	OrderSn *string `json:"order_sn,omitempty"`
	SubOrderSn *string `json:"sub_order_sn,omitempty"`
	VoucherList []PddKttOrderVoucherSyncRequestVoucherListItem `json:"voucher_list,omitempty"`
}

func (r *PddKttOrderVoucherSyncRequest) GetType() string { return "pdd.ktt.order.voucher.sync" }

func (r *PddKttOrderVoucherSyncRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "sub_order_sn", r.SubOrderSn)
	pop.SetParam(m, "voucher_list", r.VoucherList)
	return m
}

type PddKttOrderVoucherSyncRequestVoucherListItem struct {
	ExpireDate *string `json:"expire_date,omitempty"`
	ValidVerificationTimes *int `json:"valid_verification_times,omitempty"`
	VoucherId *string `json:"voucher_id,omitempty"`
	VoucherSn *string `json:"voucher_sn,omitempty"`
}
