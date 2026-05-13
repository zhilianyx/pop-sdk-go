package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddServiceAftersalesMsgSendResponse struct {
	pop.PopBaseResponse
	Response *PddServiceAftersalesMsgSendResponseResponse `json:"response,omitempty"`
}

type PddServiceAftersalesMsgSendResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddServiceAftersalesMsgSendResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddServiceAftersalesMsgSendResponseResponseResult struct {
	MsgId *string `json:"msgId,omitempty"`
}
