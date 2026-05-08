package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddFdsWaybillCancelResponse struct {
	pop.PopBaseResponse
	PddFdsWaybillCancelResponse *PddFdsWaybillCancelResponseInnerPddFdsWaybillCancelResponse `json:"pdd_fds_waybill_cancel_response,omitempty"`
}

type PddFdsWaybillCancelResponseInnerPddFdsWaybillCancelResponse struct {
	ReturnResult *bool `json:"return_result,omitempty"`
}
