package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsCpsMallUnitQueryRequest struct {
	pop.BaseRequest
}

func (r *PddGoodsCpsMallUnitQueryRequest) GetType() string { return "pdd.goods.cps.mall.unit.query" }

func (r *PddGoodsCpsMallUnitQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
