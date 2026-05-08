package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsCpsMallUnitChangeRequest struct {
	pop.BaseRequest
	Rate *int `json:"rate,omitempty"`
}

func (r *PddGoodsCpsMallUnitChangeRequest) GetType() string { return "pdd.goods.cps.mall.unit.change" }

func (r *PddGoodsCpsMallUnitChangeRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "rate", r.Rate)
	return m
}
