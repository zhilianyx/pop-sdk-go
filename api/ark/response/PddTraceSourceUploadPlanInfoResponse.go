package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTraceSourceUploadPlanInfoResponse struct {
	pop.PopBaseResponse
	Response *PddTraceSourceUploadPlanInfoResponseResponse `json:"response,omitempty"`
}

type PddTraceSourceUploadPlanInfoResponseResponse struct {
	Status *int `json:"status,omitempty"`
}
