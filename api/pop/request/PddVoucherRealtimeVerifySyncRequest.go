package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddVoucherRealtimeVerifySyncRequest struct {
	pop.BaseRequest
	Request *PddVoucherRealtimeVerifySyncRequestRequest `json:"request,omitempty"`
}

func (r *PddVoucherRealtimeVerifySyncRequest) GetType() string { return "pdd.voucher.realtime.verify.sync" }

func (r *PddVoucherRealtimeVerifySyncRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddVoucherRealtimeVerifySyncRequestRequest struct {
	OrderSn *string `json:"order_sn,omitempty"`
	Remark *string `json:"remark,omitempty"`
	SerialNo *string `json:"serial_no,omitempty"`
	ShopName *string `json:"shop_name,omitempty"`
	ShopNo *string `json:"shop_no,omitempty"`
	VerifyTime *int64 `json:"verify_time,omitempty"`
	OutVoucherId *string `json:"out_voucher_id,omitempty"`
}
