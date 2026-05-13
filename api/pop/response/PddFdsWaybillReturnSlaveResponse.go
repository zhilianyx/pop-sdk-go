package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddFdsWaybillReturnSlaveResponse struct {
	pop.PopBaseResponse
	PddFdsWaybillReturnSlaveResponse *PddFdsWaybillReturnSlaveResponseInnerPddFdsWaybillReturnSlaveResponse `json:"pdd_fds_waybill_return_slave_response,omitempty"`
}

type PddFdsWaybillReturnSlaveResponseInnerPddFdsWaybillReturnSlaveResponse struct {
	Result *bool `json:"result,omitempty"`
}
