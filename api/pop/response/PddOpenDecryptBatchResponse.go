package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOpenDecryptBatchResponse struct {
	pop.PopBaseResponse
	OpenDecryptBatchResponse *PddOpenDecryptBatchResponseOpenDecryptBatchResponse `json:"open_decrypt_batch_response,omitempty"`
}

type PddOpenDecryptBatchResponseOpenDecryptBatchResponse struct {
	DataDecryptList []PddOpenDecryptBatchResponseOpenDecryptBatchResponseDataDecryptListItem `json:"data_decrypt_list,omitempty"`
}

type PddOpenDecryptBatchResponseOpenDecryptBatchResponseDataDecryptListItem struct {
	DataTag *string `json:"data_tag,omitempty"`
	DataType *int `json:"data_type,omitempty"`
	DecryptedData *string `json:"decrypted_data,omitempty"`
	EncryptedData *string `json:"encrypted_data,omitempty"`
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	VirtualIdentifyNumber *string `json:"virtual_identify_number,omitempty"`
	VirtualNumberType *int `json:"virtual_number_type,omitempty"`
}
