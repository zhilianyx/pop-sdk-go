package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttOrderLogisticDeleteResponse struct {
	pop.PopBaseResponse
	Response *PddKttOrderLogisticDeleteResponseResponse `json:"response,omitempty"`
}

type PddKttOrderLogisticDeleteResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Success *bool `json:"success,omitempty"`
}
