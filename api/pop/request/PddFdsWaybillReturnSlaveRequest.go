package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddFdsWaybillReturnSlaveRequest struct {
	pop.BaseRequest
	Request *PddFdsWaybillReturnSlaveRequestRequest `json:"request,omitempty"`
}

func (r *PddFdsWaybillReturnSlaveRequest) GetType() string { return "pdd.fds.waybill.return.slave" }

func (r *PddFdsWaybillReturnSlaveRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddFdsWaybillReturnSlaveRequestRequest struct {
	MallMaskId *string `json:"mall_mask_id,omitempty"`
	OrderMaskSn *string `json:"order_mask_sn,omitempty"`
	WaybillCodes []*string `json:"waybill_codes,omitempty"`
	WpCode *string `json:"wp_code,omitempty"`
}
