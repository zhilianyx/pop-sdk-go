package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsCompaniesGetRequest struct {
	pop.BaseRequest
}

func (r *PddLogisticsCompaniesGetRequest) GetType() string { return "pdd.logistics.companies.get" }

func (r *PddLogisticsCompaniesGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
