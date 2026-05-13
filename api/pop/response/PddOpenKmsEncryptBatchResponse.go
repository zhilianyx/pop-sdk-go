package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOpenKmsEncryptBatchResponse struct {
	pop.PopBaseResponse
	OpenKmsEncryptBatchResponse *PddOpenKmsEncryptBatchResponseOpenKmsEncryptBatchResponse `json:"open_kms_encrypt_batch_response,omitempty"`
}

type PddOpenKmsEncryptBatchResponseOpenKmsEncryptBatchResponse struct {
	DataEncryptList []PddOpenKmsEncryptBatchResponseOpenKmsEncryptBatchResponseDataEncryptListItem `json:"data_encrypt_list,omitempty"`
}

type PddOpenKmsEncryptBatchResponseOpenKmsEncryptBatchResponseDataEncryptListItem struct {
	Data *string `json:"data,omitempty"`
	DataEncrypt *string `json:"data_encrypt,omitempty"`
	Search *bool `json:"search,omitempty"`
	Success *bool `json:"success,omitempty"`
	Type *string `json:"type,omitempty"`
}
