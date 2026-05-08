package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttPurchaseGoodsCatInfoRequest struct {
	pop.BaseRequest
}

func (r *PddKttPurchaseGoodsCatInfoRequest) GetType() string { return "pdd.ktt.purchase.goods.cat.info" }

func (r *PddKttPurchaseGoodsCatInfoRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
