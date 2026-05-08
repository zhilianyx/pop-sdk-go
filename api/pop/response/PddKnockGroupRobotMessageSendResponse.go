package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKnockGroupRobotMessageSendResponse struct {
	pop.PopBaseResponse
	Response *PddKnockGroupRobotMessageSendResponseResponse `json:"response,omitempty"`
}

type PddKnockGroupRobotMessageSendResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Success *bool `json:"success,omitempty"`
}
