package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOpenDecryptMaskBatchResponse struct {
	pop.PopBaseResponse
	OpenDecryptMaskBatchResponse *PddOpenDecryptMaskBatchResponseOpenDecryptMaskBatchResponse `json:"open_decrypt_mask_batch_response,omitempty"`
}

type PddOpenDecryptMaskBatchResponseOpenDecryptMaskBatchResponse struct {
	DataDecryptList []PddOpenDecryptMaskBatchResponseOpenDecryptMaskBatchResponseDataDecryptListItem `json:"data_decrypt_list,omitempty"`
}

type PddOpenDecryptMaskBatchResponseOpenDecryptMaskBatchResponseDataDecryptListItem struct {
	DataTag *string `json:"data_tag,omitempty"`
	DataType *int `json:"data_type,omitempty"`
	DecryptedData *string `json:"decrypted_data,omitempty"`
	EncryptedData *string `json:"encrypted_data,omitempty"`
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
}
