package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCustomsSendGoodsRecordResponse struct {
	pop.PopBaseResponse
	Response *PddCustomsSendGoodsRecordResponseResponse `json:"response,omitempty"`
}

type PddCustomsSendGoodsRecordResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *string `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}
