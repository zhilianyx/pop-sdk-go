package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddMallInfoGetRequest struct {
	pop.BaseRequest
}

func (r *PddMallInfoGetRequest) GetType() string { return "pdd.mall.info.get" }

func (r *PddMallInfoGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
