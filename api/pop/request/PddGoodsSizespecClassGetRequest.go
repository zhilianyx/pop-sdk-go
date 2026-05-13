package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsSizespecClassGetRequest struct {
	pop.BaseRequest
}

func (r *PddGoodsSizespecClassGetRequest) GetType() string { return "pdd.goods.sizespec.class.get" }

func (r *PddGoodsSizespecClassGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
