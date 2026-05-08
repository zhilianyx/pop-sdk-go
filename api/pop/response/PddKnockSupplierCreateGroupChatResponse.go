package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKnockSupplierCreateGroupChatResponse struct {
	pop.PopBaseResponse
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKnockSupplierCreateGroupChatResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKnockSupplierCreateGroupChatResponseResult struct {
	RobotToken *string `json:"robot_token,omitempty"`
}
