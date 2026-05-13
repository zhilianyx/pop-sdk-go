package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOpenDecryptMaskBatchRequest struct {
	pop.BaseRequest
	DataList []PddOpenDecryptMaskBatchRequestDataListItem `json:"data_list,omitempty"`
}

func (r *PddOpenDecryptMaskBatchRequest) GetType() string { return "pdd.open.decrypt.mask.batch" }

func (r *PddOpenDecryptMaskBatchRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "data_list", r.DataList)
	return m
}

type PddOpenDecryptMaskBatchRequestDataListItem struct {
	DataTag *string `json:"data_tag,omitempty"`
	EncryptedData *string `json:"encrypted_data,omitempty"`
}
