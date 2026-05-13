package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddVoucherAppointmentInfoSendResponse struct {
	pop.PopBaseResponse
	VoucherAppointmentInfoSendResponse *PddVoucherAppointmentInfoSendResponseVoucherAppointmentInfoSendResponse `json:"voucher_appointment_info_send_response,omitempty"`
}

type PddVoucherAppointmentInfoSendResponseVoucherAppointmentInfoSendResponse struct {
	IsSuccess *bool `json:"is_success,omitempty"`
}
