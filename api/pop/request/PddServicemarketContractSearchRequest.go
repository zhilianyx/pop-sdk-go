package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddServicemarketContractSearchRequest struct {
	pop.BaseRequest
	MallId *int64 `json:"mallId,omitempty"`
}

func (r *PddServicemarketContractSearchRequest) GetType() string { return "pdd.servicemarket.contract.search" }

func (r *PddServicemarketContractSearchRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "mallId", r.MallId)
	return m
}
