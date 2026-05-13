package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddWaybillCancelResponse struct {
	pop.PopBaseResponse
	PddWaybillCancelResponse *PddWaybillCancelResponseInnerPddWaybillCancelResponse `json:"pdd_waybill_cancel_response,omitempty"`
}

type PddWaybillCancelResponseInnerPddWaybillCancelResponse struct {
	CancelResult *bool `json:"cancel_result,omitempty"`
}
