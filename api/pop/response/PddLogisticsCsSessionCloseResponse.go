package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsCsSessionCloseResponse struct {
	pop.PopBaseResponse
	LogisticsCsSessionCloseResponse *PddLogisticsCsSessionCloseResponseLogisticsCsSessionCloseResponse `json:"logistics_cs_session_close_response,omitempty"`
}

type PddLogisticsCsSessionCloseResponseLogisticsCsSessionCloseResponse struct {
	IsSuccess *bool `json:"is_success,omitempty"`
}
