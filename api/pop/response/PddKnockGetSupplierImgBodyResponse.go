package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKnockGetSupplierImgBodyResponse struct {
	pop.PopBaseResponse
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKnockGetSupplierImgBodyResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKnockGetSupplierImgBodyResponseResult struct {
	EncryptedBody *string `json:"encrypted_body,omitempty"`
}
