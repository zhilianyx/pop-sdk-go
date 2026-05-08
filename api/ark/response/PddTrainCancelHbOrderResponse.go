package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTrainCancelHbOrderResponse struct {
	pop.PopBaseResponse
	Response *PddTrainCancelHbOrderResponseResponse `json:"response,omitempty"`
}

type PddTrainCancelHbOrderResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
}
