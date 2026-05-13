package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddPmcAccrueQueryRequest struct {
	pop.BaseRequest
}

func (r *PddPmcAccrueQueryRequest) GetType() string { return "pdd.pmc.accrue.query" }

func (r *PddPmcAccrueQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
