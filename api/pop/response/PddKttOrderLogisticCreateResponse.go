package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttOrderLogisticCreateResponse struct {
	pop.PopBaseResponse
	Response *PddKttOrderLogisticCreateResponseResponse `json:"response,omitempty"`
}

type PddKttOrderLogisticCreateResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Success *bool `json:"success,omitempty"`
}
