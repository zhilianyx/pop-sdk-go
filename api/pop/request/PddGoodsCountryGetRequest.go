package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsCountryGetRequest struct {
	pop.BaseRequest
}

func (r *PddGoodsCountryGetRequest) GetType() string { return "pdd.goods.country.get" }

func (r *PddGoodsCountryGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
