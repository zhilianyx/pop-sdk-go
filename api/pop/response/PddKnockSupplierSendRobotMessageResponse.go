package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKnockSupplierSendRobotMessageResponse struct {
	pop.PopBaseResponse
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKnockSupplierSendRobotMessageResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKnockSupplierSendRobotMessageResponseResult struct {
	FailEncryptUuidList []*string `json:"fail_encrypt_uuid_list,omitempty"`
}
