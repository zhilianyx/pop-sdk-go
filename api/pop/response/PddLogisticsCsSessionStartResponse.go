package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsCsSessionStartResponse struct {
	pop.PopBaseResponse
	LogisticsCsSessionStartResponse *PddLogisticsCsSessionStartResponseLogisticsCsSessionStartResponse `json:"logistics_cs_session_start_response,omitempty"`
}

type PddLogisticsCsSessionStartResponseLogisticsCsSessionStartResponse struct {
	IsSuccess *bool `json:"is_success,omitempty"`
}
