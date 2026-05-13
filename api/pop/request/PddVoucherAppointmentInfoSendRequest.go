package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddVoucherAppointmentInfoSendRequest struct {
	pop.BaseRequest
	OrderSn *string `json:"order_sn,omitempty"`
	OutBizNo *string `json:"out_biz_no,omitempty"`
	VoucherList []PddVoucherAppointmentInfoSendRequestVoucherListItem `json:"voucher_list,omitempty"`
	LogisticsType *int `json:"logistics_type,omitempty"`
	AppointmentTime *int64 `json:"appointment_time,omitempty"`
}

func (r *PddVoucherAppointmentInfoSendRequest) GetType() string { return "pdd.voucher.appointment.info.send" }

func (r *PddVoucherAppointmentInfoSendRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "out_biz_no", r.OutBizNo)
	pop.SetParam(m, "voucher_list", r.VoucherList)
	pop.SetParam(m, "logistics_type", r.LogisticsType)
	pop.SetParam(m, "appointment_time", r.AppointmentTime)
	return m
}

type PddVoucherAppointmentInfoSendRequestVoucherListItem struct {
	VoucherId *string `json:"voucher_id,omitempty"`
	VoucherNo *string `json:"voucher_no,omitempty"`
}
