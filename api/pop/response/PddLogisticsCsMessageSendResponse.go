package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsCsMessageSendResponse struct {
	pop.PopBaseResponse
	LogisticsCsMessageSendResponse *PddLogisticsCsMessageSendResponseLogisticsCsMessageSendResponse `json:"logistics_cs_message_send_response,omitempty"`
}

type PddLogisticsCsMessageSendResponseLogisticsCsMessageSendResponse struct {
	IsSuccess *bool `json:"is_success,omitempty"`
}
