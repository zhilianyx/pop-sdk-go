package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddFdsWaybillReturnResponse struct {
	pop.PopBaseResponse
	PddFdsWaybillReturnResponse *PddFdsWaybillReturnResponseInnerPddFdsWaybillReturnResponse `json:"pdd_fds_waybill_return_response,omitempty"`
}

type PddFdsWaybillReturnResponseInnerPddFdsWaybillReturnResponse struct {
	ReturnResult *bool `json:"return_result,omitempty"`
}
