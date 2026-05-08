package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddWarrantyOrdersIncrementGetRequest struct {
	pop.BaseRequest
	Request *PddWarrantyOrdersIncrementGetRequestRequest `json:"request,omitempty"`
}

func (r *PddWarrantyOrdersIncrementGetRequest) GetType() string { return "pdd.warranty.orders.increment.get" }

func (r *PddWarrantyOrdersIncrementGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddWarrantyOrdersIncrementGetRequestRequest struct {
	EndUpdatedAt *int64 `json:"end_updated_at,omitempty"`
	PageNo *int `json:"page_no,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	StartUpdatedAt *int64 `json:"start_updated_at,omitempty"`
}
