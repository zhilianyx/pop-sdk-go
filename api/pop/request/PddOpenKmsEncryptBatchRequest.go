package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOpenKmsEncryptBatchRequest struct {
	pop.BaseRequest
	DataList []PddOpenKmsEncryptBatchRequestDataListItem `json:"data_list,omitempty"`
}

func (r *PddOpenKmsEncryptBatchRequest) GetType() string { return "pdd.open.kms.encrypt.batch" }

func (r *PddOpenKmsEncryptBatchRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "data_list", r.DataList)
	return m
}

type PddOpenKmsEncryptBatchRequestDataListItem struct {
	Data *string `json:"data,omitempty"`
	Search *bool `json:"search,omitempty"`
	Type *string `json:"type,omitempty"`
}
