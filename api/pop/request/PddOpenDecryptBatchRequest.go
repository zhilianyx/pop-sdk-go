package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOpenDecryptBatchRequest struct {
	pop.BaseRequest
	DataList []PddOpenDecryptBatchRequestDataListItem `json:"data_list,omitempty"`
}

func (r *PddOpenDecryptBatchRequest) GetType() string { return "pdd.open.decrypt.batch" }

func (r *PddOpenDecryptBatchRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "data_list", r.DataList)
	return m
}

type PddOpenDecryptBatchRequestDataListItem struct {
	DataTag *string `json:"data_tag,omitempty"`
	EncryptedData *string `json:"encrypted_data,omitempty"`
}
