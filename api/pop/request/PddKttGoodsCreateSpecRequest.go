package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttGoodsCreateSpecRequest struct {
	pop.BaseRequest
}

func (r *PddKttGoodsCreateSpecRequest) GetType() string { return "pdd.ktt.goods.create.spec" }

func (r *PddKttGoodsCreateSpecRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
